package controllers

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"minIO/services"
	"net/http"
	"strconv"
)

type FileController struct {
	service *services.FileService
}

func NewFileController(service *services.FileService) *FileController {
	return &FileController{service: service}
}

func (fc *FileController) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB
		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")

	// Best-effort content type detection if header missing
	var reader io.Reader = file
	if contentType == "" {
		buf := make([]byte, 512)
		n, _ := io.ReadFull(file, buf)
		if n > 0 {
			contentType = http.DetectContentType(buf[:n])
			reader = io.MultiReader(bytes.NewReader(buf[:n]), file)
		}
	}

	size := header.Size
	if size <= 0 && r.ContentLength > 0 {
		size = r.ContentLength
	}

	saved, err := fc.service.UploadFile(io.NopCloser(reader), header.Filename, size, contentType)
	if err != nil {
		log.Println("upload failed:", err)
		http.Error(w, "upload failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(saved)
}

func (fc *FileController) Download(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	obj, name, err := fc.service.GetFile(id)
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}

	stat, err := obj.Stat()
	if err != nil {
		http.Error(w, "unable to stat object", http.StatusInternalServerError)
		return
	}

	if stat.ContentType != "" {
		w.Header().Set("Content-Type", stat.ContentType)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	if stat.Size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(stat.Size, 10))
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")

	if _, err := io.Copy(w, obj); err != nil {
		log.Println("stream error:", err)
	}
}
