package service

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestForkReleaseLookup(t *testing.T) {
	const forkRelease = "https://github.com/Sownix21/xS-UI/releases/tag/v1.0.1"
	for _, tc := range []struct {
		name, url, wantTag string
		status             int
		wantErr            bool
	}{
		{"no published release", "", "", 404, false},
		{"fork release", forkRelease, "v1.0.1", 200, false},
		{"upstream release", "https://github.com/alireza0/s-ui/releases/tag/v1.6.9", "", 200, true},
		{"rate limited", "", "", 403, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_ = json.NewEncoder(w).Encode(map[string]string{"tag_name": "v1.0.1", "html_url": tc.url})
			}))
			defer server.Close()
			tag, url, err := fetchLatestRelease(server.URL)
			if tag != tc.wantTag || (err != nil) != tc.wantErr || (tc.wantTag != "" && url != forkRelease) {
				t.Fatalf("release lookup returned (%q, %q, %v)", tag, url, err)
			}
		})
	}
}

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"1.6.7", "1.6.6", true},
		{"v1.7.0", "1.6.6", true},
		{"1.10.0", "1.9.9", true},
		{"1.6.6", "1.6.6", false},
		{"1.6.5", "1.6.6", false},
		{"1.6.6.1", "1.6.6", true},
		{"1.6", "1.6.0", false},
		{"1.7.0-beta", "1.6.6", false},
		{"", "1.6.6", false},
		{"1.6.7", "dev", false},
	}
	for _, tc := range cases {
		if got := isNewerVersion(tc.latest, tc.current); got != tc.want {
			t.Errorf("isNewerVersion(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestChecksumFor(t *testing.T) {
	sums := "aaa  xS-UI-linux-amd64.tar.gz\nBBB *xS-UI-linux-arm64.tar.gz\nccc  xS-UI-windows-amd64.zip\n"
	if got := checksumFor(sums, "xS-UI-linux-amd64.tar.gz"); got != "aaa" {
		t.Errorf("plain entry = %q", got)
	}
	if got := checksumFor(sums, "xS-UI-linux-arm64.tar.gz"); got != "bbb" {
		t.Errorf("binary entry = %q", got)
	}
	if got := checksumFor(sums, "xS-UI-linux-386.tar.gz"); got != "" {
		t.Errorf("missing entry = %q", got)
	}
}

func TestExtractReleaseIgnoresOtherPaths(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "r.tar.gz")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{
		"xS-UI/xS-UI":         "bin",
		"xS-UI/xS-UI.sh":      "sh",
		"../xS-UI":            "evil",
		"xS-UI/../../x":       "evil",
		"other/xS-UI.sh":      "evil",
		"xS-UI/xS-UI.service": "unit",
	} {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	f.Close()

	out := filepath.Join(dir, "out")
	os.Mkdir(out, 0700)
	if err := extractRelease(archive, out); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(out)
	if len(entries) != 3 {
		t.Fatalf("extracted %d files, want 3", len(entries))
	}
	if b, _ := os.ReadFile(filepath.Join(out, "xS-UI")); string(b) != "bin" {
		t.Errorf("xS-UI = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "xS-UI.sh")); string(b) != "sh" {
		t.Errorf("xS-UI.sh = %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "x")); err == nil {
		t.Error("an entry escaped the destination")
	}
}

func TestReleaseTagPattern(t *testing.T) {
	for tag, want := range map[string]bool{"v1.6.7": true, "1.7.0": true, "v1.7.0-beta": false, "v1;rm": false, "": false} {
		if got := releaseTagPattern.MatchString(tag); got != want {
			t.Errorf("tag %q: got %v, want %v", tag, got, want)
		}
	}
}

// The in-panel update used to overwrite s-ui.service whatever was in it. An
// operator's Environment=SUI_DB_FOLDER line went with it, and the panel came
// back on a new database beside the binary that accepts the default admin.
func TestRefreshUnitKeepsAnEditedUnit(t *testing.T) {
	const old = "[Service]\nExecStart=/usr/local/s-ui/sui\n"
	const next = "[Service]\nExecStart=/usr/local/s-ui/sui\nLimitNOFILE=1048576\n"
	const edited = "[Service]\nEnvironment=SUI_DB_FOLDER=/var/lib/s-ui\nExecStart=/usr/local/s-ui/sui\n"
	const absent = "\x00"
	cases := []struct {
		name                       string
		installed, shipped         string
		wantErr                    bool
		wantInstalled, wantShipped string
	}{
		{"untouched", old, old, false, next, next},
		{"edited", edited, old, true, edited, old},
		{"already current", next, old, false, next, next},
		{"no copy of the last release", old, absent, true, old, absent},
		{"no unit here", absent, old, true, absent, old},
	}
	for _, tc := range cases {
		dir := t.TempDir()
		released, installed, shipped := filepath.Join(dir, "released"), filepath.Join(dir, "installed"), filepath.Join(dir, "shipped")
		os.WriteFile(released, []byte(next), 0644)
		for file, body := range map[string]string{installed: tc.installed, shipped: tc.shipped} {
			if body != absent {
				os.WriteFile(file, []byte(body), 0644)
			}
		}
		if err := refreshUnit(released, installed, shipped); (err != nil) != tc.wantErr {
			t.Errorf("%s: err = %v", tc.name, err)
		}
		for file, want := range map[string]string{installed: tc.wantInstalled, shipped: tc.wantShipped} {
			got, err := os.ReadFile(file)
			if err != nil {
				got = []byte(absent)
			}
			if string(got) != want {
				t.Errorf("%s: %s = %q, want %q", tc.name, filepath.Base(file), got, want)
			}
		}
	}
}
