package webserver

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newMultipartRequest(t *testing.T, urlPath string, files map[string]string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for name, content := range files {
		pw, err := mw.CreateFormFile("file", name)
		if err != nil {
			t.Fatalf("CreateFormFile(%q): %v", name, err)
		}
		if _, err := pw.Write([]byte(content)); err != nil {
			t.Fatalf("Write(%q): %v", name, err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("Close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, urlPath, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestUploadDisabledRejectsPostAndPut(t *testing.T) {
	dir := t.TempDir()
	h := Handler(dir)

	for _, method := range []string{http.MethodPost, http.MethodPut} {
		req := httptest.NewRequest(method, "/file.txt", strings.NewReader("data"))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotImplemented {
			t.Errorf("%s with upload disabled: got status %d, want %d", method, rec.Code, http.StatusNotImplemented)
		}
	}
}

func TestPostMultipartUpload(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	var events []UploadEvent
	h := HandlerWithOptions(dir, HandlerOptions{
		Upload: true,
		OnUpload: func(ev UploadEvent) {
			events = append(events, ev)
		},
	})

	req := newMultipartRequest(t, "/sub/", map[string]string{
		"a.txt": "alpha",
		"b.txt": "beta-123",
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if len(events) != 2 {
		t.Fatalf("got %d upload events, want 2", len(events))
	}

	gotA, err := os.ReadFile(filepath.Join(sub, "a.txt"))
	if err != nil || string(gotA) != "alpha" {
		t.Fatalf("a.txt = %q (%v), want alpha", string(gotA), err)
	}
	gotB, err := os.ReadFile(filepath.Join(sub, "b.txt"))
	if err != nil || string(gotB) != "beta-123" {
		t.Fatalf("b.txt = %q (%v), want beta-123", string(gotB), err)
	}

	// Browser form submit (Accept: text/html) gets 303 redirect.
	req2 := newMultipartRequest(t, "/", map[string]string{"c.txt": "gamma"})
	req2.Header.Set("Accept", "text/html,application/xhtml+xml")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusSeeOther {
		t.Fatalf("browser submit got status %d, want 303", rec2.Code)
	}
	if loc := rec2.Header().Get("Location"); loc != "/" {
		t.Fatalf("redirect Location = %q, want /", loc)
	}
}

func TestPutUpload(t *testing.T) {
	dir := t.TempDir()
	h := HandlerWithOptions(dir, HandlerOptions{Upload: true})

	req := httptest.NewRequest(http.MethodPut, "/report.log", strings.NewReader("line1\nline2\n"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("PUT got status %d, want 201: %s", rec.Code, rec.Body.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.log"))
	if err != nil || string(data) != "line1\nline2\n" {
		t.Fatalf("report.log = %q (%v)", string(data), err)
	}

	// PUT to a directory path fails with 400.
	reqDir := httptest.NewRequest(http.MethodPut, "/", strings.NewReader("nope"))
	recDir := httptest.NewRecorder()
	h.ServeHTTP(recDir, reqDir)
	if recDir.Code != http.StatusBadRequest {
		t.Fatalf("PUT to / got status %d, want 400", recDir.Code)
	}
}

func TestUploadRenameAndOverwrite(t *testing.T) {
	t.Run("default renames duplicates", func(t *testing.T) {
		dir := t.TempDir()
		h := HandlerWithOptions(dir, HandlerOptions{Upload: true, Overwrite: false})

		for _, content := range []string{"v1", "v2", "v3"} {
			req := httptest.NewRequest(http.MethodPut, "/note.txt", strings.NewReader(content))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				t.Fatalf("upload %q failed: %d", content, rec.Code)
			}
		}

		for name, want := range map[string]string{
			"note.txt":     "v1",
			"note (1).txt": "v2",
			"note (2).txt": "v3",
		} {
			got, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || string(got) != want {
				t.Errorf("%s = %q (%v), want %q", name, string(got), err, want)
			}
		}

		for _, content := range []string{"e1", "e2"} {
			req := httptest.NewRequest(http.MethodPut, "/.env", strings.NewReader(content))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				t.Fatalf("dotfile upload failed: %d", rec.Code)
			}
		}
		gotDot, err := os.ReadFile(filepath.Join(dir, ".env (1)"))
		if err != nil || string(gotDot) != "e2" {
			t.Errorf(".env (1) = %q (%v), want e2", string(gotDot), err)
		}
	})

	t.Run("overwrite replaces in place", func(t *testing.T) {
		dir := t.TempDir()
		h := HandlerWithOptions(dir, HandlerOptions{Upload: true, Overwrite: true})

		for _, content := range []string{"old", "new"} {
			req := httptest.NewRequest(http.MethodPut, "/data.bin", strings.NewReader(content))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				t.Fatalf("overwrite upload failed: %d", rec.Code)
			}
		}
		got, err := os.ReadFile(filepath.Join(dir, "data.bin"))
		if err != nil || string(got) != "new" {
			t.Fatalf("data.bin = %q (%v), want new", string(got), err)
		}
	})
}

func TestUploadPathTraversalBlocked(t *testing.T) {
	dir := t.TempDir()
	h := HandlerWithOptions(dir, HandlerOptions{Upload: true})

	req := newMultipartRequest(t, "/", map[string]string{
		`..\..\evil.txt`: "safe",
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want 201", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(dir, "evil.txt")); err != nil {
		t.Fatalf("expected sanitized file evil.txt inside root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "evil.txt")); err == nil {
		t.Fatal("path traversal escaped root directory")
	}
}

func TestDirectoryListingAndStandaloneUploadPage(t *testing.T) {
	dir := t.TempDir()

	recReadOnly := httptest.NewRecorder()
	Handler(dir).ServeHTTP(recReadOnly, httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Contains(recReadOnly.Body.String(), `enctype="multipart/form-data"`) {
		t.Fatal("read-only listing should not contain upload form")
	}

	h := HandlerWithOptions(dir, HandlerOptions{Upload: true})
	recUpload := httptest.NewRecorder()
	h.ServeHTTP(recUpload, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(recUpload.Body.String(), `enctype="multipart/form-data"`) {
		t.Fatal("upload-enabled listing missing upload form")
	}

	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>Home</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	recIndex := httptest.NewRecorder()
	h.ServeHTTP(recIndex, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(recIndex.Body.String(), "<h1>Home</h1>") {
		t.Fatal("GET / should still serve index.html")
	}
	recPage := httptest.NewRecorder()
	h.ServeHTTP(recPage, httptest.NewRequest(http.MethodGet, "/_upload", nil))
	if recPage.Code != http.StatusOK || !strings.Contains(recPage.Body.String(), `enctype="multipart/form-data"`) {
		t.Fatalf("GET /_upload failed: status=%d", recPage.Code)
	}
}

func TestRenderQRAndAccessURL(t *testing.T) {
	u4 := accessURL("127.0.0.1", 8080)
	if !strings.HasSuffix(u4, "127.0.0.1:8080/") {
		t.Errorf("accessURL(ipv4) = %q", u4)
	}
	u6 := accessURL("::1", 8080)
	if !strings.HasSuffix(u6, "[::1]:8080/") {
		t.Errorf("accessURL(ipv6) = %q", u6)
	}
	qr, err := renderQR(u4)
	if err != nil || len(qr) == 0 {
		t.Fatalf("renderQR failed: err=%v len=%d", err, len(qr))
	}
	var imgBuf bytes.Buffer
	if err := renderQRImage(&imgBuf, u4); err != nil {
		t.Fatalf("renderQRImage failed: %v", err)
	}
	if imgBuf.Len() == 0 {
		t.Fatal("renderQRImage produced empty output")
	}
	if !strings.Contains(imgBuf.String(), "name=") || !strings.Contains(imgBuf.String(), "size=") {
		t.Errorf("expected OSC 1337 name/size metadata, got %q", imgBuf.String()[:min(80, imgBuf.Len())])
	}
}

func TestIsVirtualInterface(t *testing.T) {
	for _, name := range []string{"utun4", "docker0", "br-1234", "vethabc", "tailscale0", "vmnet1", "awdl0", "bridge0"} {
		if !isVirtualInterface(name) {
			t.Errorf("expected %q to be classified as virtual", name)
		}
	}
	for _, name := range []string{"en0", "en1", "eth0", "wlan0"} {
		if isVirtualInterface(name) {
			t.Errorf("expected %q to be classified as physical", name)
		}
	}
}
