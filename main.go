package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var uploadDir = "/data"

type IndexPage struct {
	Files []FileInfo
}

type FileInfo struct {
	Name     string
	Size     string
	TimeAgo  string
	ID       string
}

func main() {
	os.MkdirAll(uploadDir, 0777)

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/upload", uploadHandler)
	http.HandleFunc("/f/", serveHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("filebin listening on :%s\n", port)
	http.ListenAndServe(":"+port, nil)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	entries, _ := os.ReadDir(uploadDir)
	var files []FileInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, _ := e.Info()
		files = append(files, FileInfo{
			Name:    info.Name(),
			Size:    formatBytes(info.Size()),
			TimeAgo: time.Since(info.ModTime()).Truncate(time.Second).String(),
			ID:      info.Name(),
		})
	}

	tmpl := `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>filebin</title>
<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
body { font-family: system-ui, sans-serif; background: #0f0f0f; color: #e0e0e0; max-width: 720px; margin: 0 auto; padding: 2rem; }
h1 { font-size: 1.5rem; margin-bottom: 0.25rem; color: #fff; }
p.sub { color: #888; margin-bottom: 2rem; font-size: 0.875rem; }
form { display: flex; gap: 0.5rem; margin-bottom: 2rem; }
input[type=file] { flex: 1; background: #1a1a1a; border: 1px solid #333; color: #e0e0e0; padding: 0.5rem; border-radius: 4px; font-size: 0.875rem; }
button { background: #2d7d46; color: #fff; border: none; padding: 0.5rem 1.25rem; border-radius: 4px; cursor: pointer; font-size: 0.875rem; }
button:hover { background: #3a9e58; }
table { width: 100%; border-collapse: collapse; }
th { text-align: left; color: #888; font-weight: 500; font-size: 0.75rem; text-transform: uppercase; padding: 0.5rem 0; border-bottom: 1px solid #222; }
td { padding: 0.625rem 0; border-bottom: 1px solid #181818; font-size: 0.875rem; }
a { color: #6abf8a; text-decoration: none; }
a:hover { text-decoration: underline; }
.empty { text-align: center; color: #555; padding: 3rem 0; }
.size { color: #666; font-size: 0.75rem; }
.time { color: #555; font-size: 0.75rem; }
</style>
</head>
<body>
<h1>filebin</h1>
<p class="sub">upload. share. done.</p>
<form action="/upload" method="post" enctype="multipart/form-data">
<input type="file" name="file" required>
<button type="submit">Upload</button>
</form>
{{if .Files}}
<table>
<tr><th>Name</th><th>Size</th><th>Age</th></tr>
{{range .Files}}
<tr>
<td><a href="/f/{{.ID}}" download="{{.Name}}">{{.Name}}</a></td>
<td class="size">{{.Size}}</td>
<td class="time">{{.TimeAgo}}</td>
</tr>
{{end}}
</table>
{{else}}
<div class="empty">no files yet — upload one above</div>
{{end}}
</body>
</html>`
	t, _ := template.New("index").Parse(tmpl)
	t.Execute(w, files)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	defer file.Close()

	id := randomID()
	ext := filepath.Ext(header.Filename)
	dst, err := os.Create(filepath.Join(uploadDir, id+ext))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer dst.Close()

	io.Copy(dst, file)
	http.Redirect(w, r, "/", 303)
}

func serveHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/f/"):]
	if id == "" {
		http.NotFound(w, r)
		return
	}

	entries, _ := os.ReadDir(uploadDir)
	for _, e := range entries {
		if e.Name() == id {
			w.Header().Set("Content-Disposition", "attachment; filename=\""+e.Name()+"\"")
			http.ServeFile(w, r, filepath.Join(uploadDir, e.Name()))
			return
		}
	}
	http.NotFound(w, r)
}

func randomID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func formatBytes(b int64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(b)/(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}
