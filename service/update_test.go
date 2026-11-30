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
	sums := "aaa  xS-SUI-linux-amd64.tar.gz\nBBB *xS-SUI-linux-arm64.tar.gz\nccc  xS-SUI-windows-amd64.zip\n"
	if got := checksumFor(sums, "xS-SUI-linux-amd64.tar.gz"); got != "aaa" {
		t.Errorf("plain entry = %q", got)
	}
	if got := checksumFor(sums, "xS-SUI-linux-arm64.tar.gz"); got != "bbb" {
		t.Errorf("binary entry = %q", got)
	}
	if got := checksumFor(sums, "xS-SUI-linux-386.tar.gz"); got != "" {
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
		"xS-SUI/xS-SUI":         "bin",
		"xS-SUI/xS-SUI.sh":      "sh",
		"../xS-SUI":             "evil",
		"xS-SUI/../../x":        "evil",
		"other/xS-SUI.sh":       "evil",
		"xS-SUI/xS-SUI.service": "unit",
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
	if b, _ := os.ReadFile(filepath.Join(out, "xS-SUI")); string(b) != "bin" {
		t.Errorf("xS-SUI = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "xS-SUI.sh")); string(b) != "sh" {
		t.Errorf("xS-SUI.sh = %q", b)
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
