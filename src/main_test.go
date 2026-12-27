package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticRequests(t *testing.T) {
	var config Config
	root := t.TempDir()
	config.Git.LocalPath = root
	request := func(path string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		handler(&config, w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d", path, w.Code, want)
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: missing content security policy", path)
		}
		return w
	}

	request("/missing.css", http.StatusNotFound)
	config.Git.LocalPath = filepath.Join(root, "missing")
	request("/page.html", http.StatusInternalServerError)
	config.Git.LocalPath = root

	blocked := filepath.Join(root, "unreadable")
	if err := os.Mkdir(blocked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, dir := range []string{root, blocked} {
			if err := os.Chmod(dir, 0700); err != nil {
				t.Error(err)
			}
		}
	})
	for name, contentType := range map[string]string{
		"page.html": "text/html; charset=utf-8",
		"site.css":  "text/css; charset=utf-8",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		w := request("/"+name, http.StatusOK)
		if w.Header().Get("Content-Type") != contentType || w.Body.String() != name {
			t.Errorf("%s: got %q, body %q", name, w.Header().Get("Content-Type"), w.Body.String())
		}
	}

	if _, err := os.ReadDir(blocked); err == nil {
		t.Log("directory permissions are not enforced for this user")
		return
	} else if !os.IsPermission(err) {
		t.Fatal(err)
	}
	request("/", http.StatusInternalServerError)
	request("/unsupported.txt", http.StatusInternalServerError)

	// The file remains accessible by name, but the root cannot be listed.
	if err := os.Chmod(root, 0111); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(filepath.Join(root, "page.html")); err != nil {
		t.Fatal(err)
	}
	request("/page.html", http.StatusInternalServerError)
}
