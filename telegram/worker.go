package telegram

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed LICENSE worker/__main__.py worker/xsui_bot/*.py
var sources embed.FS

//go:embed requirements.txt
var requirements []byte

func validateWebPanelURL(value string) error {
	if value == "" {
		return nil
	}
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("the optional subscriber web page needs an absolute HTTPS URL")
	}
	return nil
}

func writeWorker(dir string) (string, error) {
	file, err := os.CreateTemp(dir, "worker-*.pyz")
	if err != nil {
		return "", err
	}
	files, _ := fs.Sub(sources, "worker")
	writer := zip.NewWriter(file)
	err = writer.AddFS(files)
	if err == nil {
		license, _ := sources.ReadFile("LICENSE")
		entry, e := writer.Create("LICENSE")
		if e == nil {
			_, e = entry.Write(license)
		}
		err = e
	}
	err = errors.Join(err, writer.Close(), file.Close())
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

func pythonRuntime(ctx context.Context, dir string) (string, error) {
	if python := os.Getenv("XSUI_BOT_PYTHON"); python != "" {
		if !filepath.IsAbs(python) {
			return "", errors.New("python")
		}
		return python, nil
	}
	name := "python3"
	if runtime.GOOS == "windows" {
		name = "python"
	}
	system, err := exec.LookPath(name)
	if err != nil {
		return "", errors.New("python")
	}
	sum := sha256.Sum256(requirements)
	venv := filepath.Join(dir, "venv-"+hex.EncodeToString(sum[:6]))
	python := filepath.Join(venv, "bin", "python")
	if runtime.GOOS == "windows" {
		python = filepath.Join(venv, "Scripts", "python.exe")
	}
	ready := filepath.Join(venv, ".installed")
	if _, err = os.Stat(ready); err == nil {
		if _, err = os.Stat(python); err == nil {
			return python, nil
		}
	}
	if err = exec.CommandContext(ctx, system, "-I", "-c", "import sys; sys.exit(sys.version_info < (3,10))").Run(); err != nil {
		return "", errors.New("python")
	}
	if err = exec.CommandContext(ctx, system, "-I", "-m", "venv", venv).Run(); err != nil {
		return "", errors.New("venv")
	}
	req := filepath.Join(venv, "requirements.txt")
	if err = os.WriteFile(req, requirements, 0600); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, python, "-I", "-m", "pip", "--isolated", "install", "--disable-pip-version-check", "--no-input", "-r", req)
	if err = cmd.Run(); err != nil {
		return "", errors.New("dependencies")
	}
	return python, os.WriteFile(ready, nil, 0600)
}

func (m *Manager) run(ctx context.Context, cfg Settings) {
	dir, err := filepath.Abs(m.dir)
	if err != nil {
		m.state.Store("storage")
		return
	}
	stateDir := filepath.Join(dir, "data")
	if err = os.MkdirAll(stateDir, 0700); err != nil {
		m.state.Store("storage")
		return
	}
	python, err := pythonRuntime(ctx, dir)
	if err != nil {
		switch err.Error() {
		case "python", "venv", "dependencies":
			m.state.Store(err.Error())
		default:
			m.state.Store("storage")
		}
		return
	}
	archive, err := writeWorker(dir)
	if err != nil {
		m.state.Store("storage")
		return
	}
	defer os.Remove(archive)
	token := rand.Text()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		m.state.Store("failed")
		return
	}
	server := &http.Server{Handler: m.handler(token, cfg.Host), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 5 * time.Minute, WriteTimeout: 5 * time.Minute}
	go server.Serve(listener)
	defer server.Close()
	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, python, "-I", "-u", archive)
		cmd.Dir = stateDir
		cmd.Env = append(os.Environ(), "DATA_DIR="+stateDir, "SUI_HOST=http://"+listener.Addr().String(), "SUI_TOKEN="+token,
			"XSUI_PUBLIC_HOST="+cfg.Host, "BOT_TOKEN="+cfg.Token, "ADMIN_TELEGRAM_ID="+cfg.AdminID, "BOT_DISPLAY_NAME=xS-UI Bot", "DB_NAME=xS-UI",
			"WEB_PANEL_BASE_URL="+cfg.WebPanelURL, "BOT_LOG_FILE=")
		if runtime.GOOS != "windows" {
			cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
		}
		cmd.WaitDelay = 5 * time.Second
		out, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			m.state.Store("python")
			return
		}
		m.state.Store("connecting")
		scan := bufio.NewScanner(out)
		for scan.Scan() {
			if strings.TrimSpace(scan.Text()) == "XSUI_READY" {
				m.state.Store("running")
			}
		}
		err = cmd.Wait()
		if ctx.Err() != nil {
			return
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 78 {
			m.state.Store("invalid")
			return
		}
		m.state.Store("retrying")
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
}
