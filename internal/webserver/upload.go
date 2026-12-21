package webserver

import (
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// UploadEvent describes a single file saved by an upload request.
type UploadEvent struct {
	Filename string
	Path     string
	Size     int64
}

// HandlerOptions configures HandlerWithOptions.
type HandlerOptions struct {
	Upload    bool              // allow file uploads via POST (multipart) and PUT
	Overwrite bool              // overwrite existing files instead of renaming
	OnUpload  func(UploadEvent) // optional hook invoked after each file is saved
}

// handlePostUpload streams multipart/form-data file parts to the target
// directory below root. Each part is written to a temporary file in the same
// directory and renamed atomically on completion.
func handlePostUpload(w http.ResponseWriter, r *http.Request, root string, opts HandlerOptions) {
	urlPath := r.URL.Path
	if urlPath == "/_upload" {
		urlPath = "/"
	}

	targetDir, ok := translatePath(root, urlPath)
	if !ok {
		sendError(w, http.StatusNotFound, "Target directory not found.")
		return
	}
	info, err := os.Stat(targetDir)
	if err != nil || !info.IsDir() {
		sendError(w, http.StatusNotFound, "Target directory not found.")
		return
	}

	mr, err := r.MultipartReader()
	if err != nil {
		sendError(w, http.StatusBadRequest, "Expected multipart/form-data request.")
		return
	}

	var saved []UploadEvent
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			sendError(w, http.StatusBadRequest, "Failed to read upload stream.")
			return
		}

		rawName := part.FileName()
		if rawName == "" {
			_ = part.Close()
			continue
		}

		safeName, err := sanitizeFilename(rawName)
		if err != nil {
			_ = part.Close()
			sendError(w, http.StatusBadRequest, err.Error())
			return
		}

		ev, err := saveStream(targetDir, safeName, part, opts.Overwrite)
		_ = part.Close()
		if err != nil {
			sendError(w, http.StatusInternalServerError, "Failed to save uploaded file.")
			return
		}

		saved = append(saved, ev)
		if opts.OnUpload != nil {
			opts.OnUpload(ev)
		}
	}

	if len(saved) == 0 {
		sendError(w, http.StatusBadRequest, "No file provided in upload.")
		return
	}

	// Browser plain form submit: redirect back to the directory (PRG pattern).
	if r.Header.Get("X-Requested-With") == "" && strings.Contains(r.Header.Get("Accept"), "text/html") {
		redirectTo := urlPath
		if !strings.HasSuffix(redirectTo, "/") {
			redirectTo += "/"
		}
		http.Redirect(w, r, redirectTo, http.StatusSeeOther)
		return
	}

	var b strings.Builder
	for _, ev := range saved {
		fmt.Fprintf(&b, "Uploaded %s (%s)\n", ev.Filename, formatBytes(ev.Size))
	}
	body := b.String()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusCreated)
	io.WriteString(w, body)
}

// handlePutUpload streams the raw request body to the file path specified in
// r.URL.Path (e.g. `curl -T report.tar.gz http://host:8000/`).
func handlePutUpload(w http.ResponseWriter, r *http.Request, root string, opts HandlerOptions) {
	if strings.HasSuffix(r.URL.Path, "/") {
		sendError(w, http.StatusBadRequest, "PUT target must include a filename.")
		return
	}

	fullPath, ok := translatePath(root, r.URL.Path)
	if !ok || fullPath == root {
		sendError(w, http.StatusBadRequest, "Invalid upload path.")
		return
	}

	targetDir := filepath.Dir(fullPath)
	info, err := os.Stat(targetDir)
	if err != nil || !info.IsDir() {
		sendError(w, http.StatusNotFound, "Target directory not found.")
		return
	}

	safeName, err := sanitizeFilename(filepath.Base(fullPath))
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	ev, err := saveStream(targetDir, safeName, r.Body, opts.Overwrite)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to save uploaded file.")
		return
	}
	if opts.OnUpload != nil {
		opts.OnUpload(ev)
	}

	body := fmt.Sprintf("Uploaded %s (%s)\n", ev.Filename, formatBytes(ev.Size))
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusCreated)
	io.WriteString(w, body)
}

// saveStream writes src to a temporary file inside targetDir and atomically
// renames it to the resolved destination path.
func saveStream(targetDir, safeName string, src io.Reader, overwrite bool) (UploadEvent, error) {
	tmp, err := os.CreateTemp(targetDir, ".lingbox-upload-*")
	if err != nil {
		return UploadEvent{}, err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	n, err := io.Copy(tmp, src)
	if err != nil {
		_ = tmp.Close()
		return UploadEvent{}, err
	}
	if err := tmp.Close(); err != nil {
		return UploadEvent{}, err
	}

	destPath, finalName := resolveDestPath(targetDir, safeName, overwrite)
	if err := os.Rename(tmpPath, destPath); err != nil {
		return UploadEvent{}, err
	}
	cleanup = false

	return UploadEvent{
		Filename: finalName,
		Path:     destPath,
		Size:     n,
	}, nil
}

// sanitizeFilename strips any directory components and rejects unsafe names.
func sanitizeFilename(raw string) (string, error) {
	if strings.ContainsRune(raw, '\x00') {
		return "", errors.New("invalid filename")
	}
	normalized := strings.ReplaceAll(raw, "\\", "/")
	name := path.Base(normalized)
	if name == "" || name == "." || name == ".." || name == "/" {
		return "", errors.New("invalid filename")
	}
	return name, nil
}

// resolveDestPath returns the final filesystem path and filename inside dir.
// When overwrite is false and name already exists, it appends " (1)", " (2)", ...
// before the extension (or at the end for dotfiles like ".env").
func resolveDestPath(dir, name string, overwrite bool) (string, string) {
	candidate := filepath.Join(dir, name)
	if overwrite {
		return candidate, name
	}
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate, name
	}

	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if stem == "" {
		// Dotfile with no other stem (e.g. ".env")
		stem = name
		ext = ""
	}

	for i := 1; ; i++ {
		altName := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		altPath := filepath.Join(dir, altName)
		if _, err := os.Stat(altPath); os.IsNotExist(err) {
			return altPath, altName
		}
	}
}

// formatBytes renders a byte size in a short human-readable string.
func formatBytes(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n < kb:
		return fmt.Sprintf("%d B", n)
	case n < mb:
		return fmt.Sprintf("%.1f KB", float64(n)/kb)
	case n < gb:
		return fmt.Sprintf("%.1f MB", float64(n)/mb)
	default:
		return fmt.Sprintf("%.2f GB", float64(n)/gb)
	}
}

// uploadWidgetHTML returns a self-contained drag-and-drop upload block
// embedded at the top of directory listings (and on /_upload).
func uploadWidgetHTML(actionURL string) string {
	escapedAction := html.EscapeString(actionURL)
	return fmt.Sprintf(`<style>
.lb-upload{margin:12px 0 18px;padding:16px;border:2px dashed #9aa5b1;border-radius:8px;background:#f8fafc;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;max-width:640px}
.lb-upload.drag{border-color:#2563eb;background:#eff6ff}
.lb-upload form{display:flex;flex-wrap:wrap;gap:10px;align-items:center;margin:0}
.lb-upload button{padding:6px 14px;border:none;border-radius:5px;background:#2563eb;color:#fff;font-size:14px;cursor:pointer}
.lb-upload button:hover{background:#1d4ed8}
.lb-upload-hint{margin:8px 0 0;font-size:12px;color:#64748b}
.lb-upload-status{margin:8px 0 0;font-size:13px;color:#0f172a;white-space:pre-line}
</style>
<div class="lb-upload" id="lb-drop">
<form id="lb-form" method="post" action="%s" enctype="multipart/form-data">
<input id="lb-files" type="file" name="file" multiple required>
<button type="submit">Upload</button>
</form>
<div class="lb-upload-hint">Drop files here or choose files to upload to this directory.</div>
<div class="lb-upload-status" id="lb-status"></div>
</div>
<script>
(function(){
  var box=document.getElementById("lb-drop"),form=document.getElementById("lb-form"),
      input=document.getElementById("lb-files"),status=document.getElementById("lb-status");
  function send(files){
    if(!files||!files.length)return;
    var fd=new FormData();
    for(var i=0;i<files.length;i++)fd.append("file",files[i]);
    var xhr=new XMLHttpRequest();
    xhr.open("POST",form.action,true);
    xhr.setRequestHeader("X-Requested-With","fetch");
    xhr.upload.onprogress=function(e){
      if(e.lengthComputable){
        status.textContent="Uploading... "+Math.round(e.loaded*100/e.total)+"%%";
      }
    };
    xhr.onload=function(){
      if(xhr.status>=200&&xhr.status<300){
        status.textContent=xhr.responseText.trim()||"Upload complete.";
        setTimeout(function(){location.reload();},400);
      }else{
        status.textContent="Upload failed ("+xhr.status+").";
      }
    };
    xhr.onerror=function(){status.textContent="Upload failed (network error).";};
    xhr.send(fd);
  }
  form.addEventListener("submit",function(e){e.preventDefault();send(input.files);});
  ["dragenter","dragover"].forEach(function(ev){
    box.addEventListener(ev,function(e){e.preventDefault();box.classList.add("drag");});
  });
  ["dragleave","drop"].forEach(function(ev){
    box.addEventListener(ev,function(e){e.preventDefault();box.classList.remove("drag");});
  });
  box.addEventListener("drop",function(e){send(e.dataTransfer.files);});
})();
</script>
`, escapedAction)
}

// serveUploadPage serves a standalone upload page at /_upload (useful when the
// served directory contains an index.html that shadows the directory listing).
func serveUploadPage(w http.ResponseWriter) {
	body := "<!DOCTYPE HTML>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<title>Upload files</title>\n</head>\n<body>\n<h1>Upload files</h1>\n<hr>\n" +
		uploadWidgetHTML("/") +
		"<p><a href=\"/\">Back to /</a></p>\n</body>\n</html>\n"
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, body)
}
