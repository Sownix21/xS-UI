package web

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Use a weak validator so compressed and uncompressed responses can share it.
func frontendETag(data []byte) string {
	return fmt.Sprintf(`W/"%x"`, sha256.Sum256(data))
}

func mountFrontend(engine *gin.Engine, files fs.FS, base string, loggedIn func(*gin.Context) bool) error {
	// BASE_URL is fixed for the lifetime of this router. Hash the rendered
	// document so rebuilding the same version also invalidates stale HTML.
	t, err := template.New("").Funcs(engine.FuncMap).ParseFS(files, "html/index.html")
	if err != nil {
		return err
	}
	var index bytes.Buffer
	if err := t.ExecuteTemplate(&index, "index.html", gin.H{"BASE_URL": base}); err != nil {
		return err
	}
	tag := frontendETag(index.Bytes())

	// Vite gives every file in build/ a content-derived URL. Public files
	// such as the manifest keep their names and need their own validators.
	const prefix = "html/assets/"
	assets := make(map[string]string)
	err = fs.WalkDir(files, "html", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasPrefix(path, prefix) {
			return err
		}
		name := strings.TrimPrefix(path, prefix)
		if strings.HasPrefix(name, "build/") {
			assets[name] = ""
			return nil
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		assets[name] = frontendETag(data)
		return nil
	})
	if err != nil {
		return err
	}
	fileServer := http.FS(files)
	serveAsset := func(c *gin.Context) {
		name := strings.TrimPrefix(c.Param("filepath"), "/")
		validator, ok := assets[name]
		if !ok {
			c.Status(http.StatusNotFound)
			return
		}
		if validator == "" {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "public, no-cache")
			c.Header("ETag", validator)
		}
		c.FileFromFS("/"+prefix+name, fileServer)
	}
	engine.GET(base+"assets/*filepath", serveAsset)
	engine.HEAD(base+"assets/*filepath", serveAsset)

	engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == strings.TrimSuffix(base, "/") {
			c.Redirect(http.StatusTemporaryRedirect, base)
			return
		}
		if !strings.HasPrefix(path, base) {
			c.String(http.StatusNotFound, "")
			return
		}
		// Check the session before allowing a conditional request to return 304.
		login := base + "login"
		if path != login && !loggedIn(c) {
			c.Redirect(http.StatusTemporaryRedirect, login)
			return
		}
		if path == login && loggedIn(c) {
			c.Redirect(http.StatusTemporaryRedirect, base)
			return
		}
		c.Header("Cache-Control", "private, no-cache")
		c.Header("ETag", tag)
		c.Header("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(c.Writer, c.Request, "index.html", time.Time{}, bytes.NewReader(index.Bytes()))
	})
	return nil
}
