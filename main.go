package main

import (
	"bytes"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/siasalar/photo-to-webp/internal/converter"
)

//go:embed web
var webFS embed.FS

const maxUploadSize = 50 << 20 // 50 MB

func main() {
	port := flag.Int("port", 8080, "server port")
	flag.Parse()

	if p := os.Getenv("PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			*port = v
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/convert", handleConvert)

	webContent, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(webContent)))

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Photo-To-WebP server running at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "File too large (max 50 MB)", http.StatusRequestEntityTooLarge)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Failed to read uploaded file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	quality := 80
	if q := r.FormValue("quality"); q != "" {
		if v, err := strconv.Atoi(q); err == nil && v >= 1 && v <= 100 {
			quality = v
		}
	}

	lossless := r.FormValue("lossless") == "true"

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(file); err != nil {
		http.Error(w, "Failed to read file data", http.StatusInternalServerError)
		return
	}

	result, err := converter.ToWebP(buf.Bytes(), quality, lossless)
	if err != nil {
		http.Error(w, "Conversion failed: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	name := strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename)) + ".webp"

	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	w.Header().Set("Content-Length", strconv.Itoa(len(result)))
	w.Write(result)
}
