package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func saveUploadedImage(r *http.Request, fieldName, uploadRoot, subDir string, maxBytes int64) (string, error) {
	file, header, err := r.FormFile(fieldName)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) || errors.Is(err, http.ErrNotMultipart) {
			return "", nil
		}
		return "", err
	}
	defer file.Close()

	if header.Size > maxBytes {
		return "", fmt.Errorf("ukuran file %s melebihi batas maksimal %d MB", fieldName, maxBytes/(1024*1024))
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png":
	default:
		return "", fmt.Errorf("format file %s harus JPG, JPEG, atau PNG", fieldName)
	}

	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	ct := http.DetectContentType(buf[:n])
	if ct != "image/jpeg" && ct != "image/png" {
		return "", fmt.Errorf("isi file %s bukan gambar JPG/PNG yang valid", fieldName)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	dir := filepath.Join(uploadRoot, subDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	randBytes := make([]byte, 12)
	_, _ = rand.Read(randBytes)
	name := hex.EncodeToString(randBytes) + ext
	dstPath := filepath.Join(dir, name)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(file, maxBytes+1)); err != nil {
		_ = os.Remove(dstPath)
		return "", err
	}

	return filepath.ToSlash(filepath.Join(subDir, name)), nil
}
