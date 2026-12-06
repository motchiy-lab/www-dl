package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestYtdlpHandlerRejectsMissingOrInvalidID(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "missing id", path: "/ytdlp"},
		{name: "path traversal", path: "/ytdlp?id=..%2Fsecret"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			ytdlpHandler(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestYtdlpHandlerServesSingleFileAndIgnoresDirectories(t *testing.T) {
	setDownloadDir(t, t.TempDir())
	taskDir := filepath.Join(cfg.YtdlpDownloadDir, "task-1")
	if err := os.MkdirAll(filepath.Join(taskDir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(taskDir, "video.mp4"), []byte("video bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	ytdlpHandler(response, httptest.NewRequest(http.MethodGet, "/ytdlp?id=task-1", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Body.String(); got != "video bytes" {
		t.Fatalf("body = %q, want %q", got, "video bytes")
	}
	if got := response.Header().Get("Content-Disposition"); !strings.Contains(got, `filename="video.mp4"`) {
		t.Fatalf("Content-Disposition = %q, want filename video.mp4", got)
	}
}

func TestYtdlpHandlerRejectsMultipleFiles(t *testing.T) {
	setDownloadDir(t, t.TempDir())
	taskDir := filepath.Join(cfg.YtdlpDownloadDir, "task-1")
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"first.mp4", "second.mp4"} {
		if err := os.WriteFile(filepath.Join(taskDir, name), []byte("video"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	response := httptest.NewRecorder()
	ytdlpHandler(response, httptest.NewRequest(http.MethodGet, "/ytdlp?id=task-1", nil))
	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestYtdlpHandlerReturnsNotFoundForMissingTask(t *testing.T) {
	setDownloadDir(t, t.TempDir())

	response := httptest.NewRecorder()
	ytdlpHandler(response, httptest.NewRequest(http.MethodGet, "/ytdlp?id=missing", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func setDownloadDir(t *testing.T, dir string) {
	t.Helper()
	previous := cfg
	cfg.YtdlpDownloadDir = dir
	t.Cleanup(func() { cfg = previous })
}
