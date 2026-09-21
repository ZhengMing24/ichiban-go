package admin

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const maxUploadBytes = 5 << 20

var uploadExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

var errUploadTooLarge = errors.New("圖片不可超過 5MB")
var errUploadType = errors.New("只接受 JPG、PNG、WebP 或 GIF 圖片")

// saveUpload stores an uploaded image as <uploadDir>/<dir>/<base>-<random>.<ext>
// (dir is the product ID, so each product's images stay in one folder) and returns its public URL.
func (h *Handler) saveUpload(fh *multipart.FileHeader, dir, base string) (string, error) {
	if fh.Size > maxUploadBytes {
		return "", errUploadTooLarge
	}
	src, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxUploadBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxUploadBytes {
		return "", errUploadTooLarge
	}
	ext, ok := uploadExtensions[http.DetectContentType(data)]
	if !ok {
		return "", errUploadType
	}

	if err := os.MkdirAll(filepath.Join(h.uploadDir, dir), 0o755); err != nil {
		return "", fmt.Errorf("save upload: %w", err)
	}
	name := base + "-" + uuid.NewString()[:8] + ext
	if err := os.WriteFile(filepath.Join(h.uploadDir, dir, name), data, 0o644); err != nil {
		return "", fmt.Errorf("save upload: %w", err)
	}
	return "/uploads/" + dir + "/" + name, nil
}

// removeUpload deletes a file previously returned by saveUpload; other URLs are ignored.
func (h *Handler) removeUpload(url string) {
	url, _, _ = strings.Cut(url, "?") // ignore cache-busting query strings
	rel, ok := strings.CutPrefix(url, "/uploads/")
	if !ok {
		return
	}
	// Accept "<file>" or "<product>/<file>" only; never anything that could escape uploadDir.
	parts := strings.Split(rel, "/")
	if len(parts) > 2 {
		return
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || p != filepath.Base(p) {
			return
		}
	}
	_ = os.Remove(filepath.Join(h.uploadDir, filepath.Join(parts...)))
}

// removeUploadDir deletes a product's upload folder if it is empty; folders with
// files nobody references any more (e.g. copied in by hand) are left alone.
func (h *Handler) removeUploadDir(dir string) {
	if dir == "" || dir == "." || dir == ".." || dir != filepath.Base(dir) {
		return
	}
	_ = os.Remove(filepath.Join(h.uploadDir, dir))
}

// formImage handles an optional file input plus a "remove" checkbox.
// It returns the new image URL and whether it changed.
func (h *Handler) formImage(form *multipart.Form, field, current, dir, base string) (string, bool, error) {
	if form != nil {
		if files := form.File[field]; len(files) > 0 && files[0].Size > 0 {
			url, err := h.saveUpload(files[0], dir, base)
			if err != nil {
				return current, false, err
			}
			return url, true, nil
		}
		if vals := form.Value["remove_"+field]; len(vals) > 0 && vals[0] == "1" && current != "" {
			return "", true, nil
		}
	}
	return current, false, nil
}
