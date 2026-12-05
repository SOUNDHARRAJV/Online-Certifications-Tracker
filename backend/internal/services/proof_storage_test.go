package services

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildMultipartFileHeader(t *testing.T, fieldName, fileName string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		t.Fatalf("parse multipart: %v", err)
	}
	_, header, err := req.FormFile(fieldName)
	if err != nil {
		t.Fatalf("form file: %v", err)
	}
	return header
}

func TestProofStorageValidatesTypesAndPreventsTraversal(t *testing.T) {
	dir := t.TempDir()
	storage, err := NewProofStorage(dir, 1024*1024)
	if err != nil {
		t.Fatalf("NewProofStorage(): %v", err)
	}

	validFiles := []struct {
		name     string
		bytes    []byte
		wantExt  string
		wantMIME string
	}{
		{"../../evil/cert.pdf", []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n"), ".pdf", "application/pdf"},
		{"photo.jpeg", append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte("A"), 32)...), ".jpg", "image/jpeg"},
		{"badge.png", append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}, bytes.Repeat([]byte{0}, 24)...), ".png", "image/png"},
	}

	for _, vf := range validFiles {
		t.Run("accepts_"+vf.wantExt, func(t *testing.T) {
			fh := buildMultipartFileHeader(t, "file", vf.name, vf.bytes)
			stored, err := storage.ValidateAndSave(42, fh)
			if err != nil {
				t.Fatalf("ValidateAndSave() error = %v", err)
			}
			if !strings.HasPrefix(stored, "proof_enr42_") || !strings.HasSuffix(stored, vf.wantExt) {
				t.Fatalf("unexpected generated filename %q", stored)
			}
			if strings.Contains(stored, "..") || strings.Contains(stored, "/") || strings.Contains(stored, "\\") {
				t.Fatalf("stored filename contained path separators: %q", stored)
			}
			absPath, contentType, _, err := storage.Open(stored)
			if err != nil {
				t.Fatalf("Open() error = %v", err)
			}
			if contentType != vf.wantMIME {
				t.Fatalf("contentType = %q, want %q", contentType, vf.wantMIME)
			}
			if filepath.Dir(absPath) != dir {
				t.Fatalf("stored outside baseDir: %q vs %q", absPath, dir)
			}
		})
	}

	t.Run("rejects disguised executable or script", func(t *testing.T) {
		fh := buildMultipartFileHeader(t, "file", "fake.pdf", []byte("<script>alert(1)</script>"))
		if _, err := storage.ValidateAndSave(1, fh); !errors.Is(err, ErrProofFileInvalidType) {
			t.Fatalf("err = %v, want ErrProofFileInvalidType", err)
		}
	})

	t.Run("rejects disallowed extension", func(t *testing.T) {
		fh := buildMultipartFileHeader(t, "file", "shell.sh", []byte("#!/bin/sh\necho hi"))
		if _, err := storage.ValidateAndSave(1, fh); !errors.Is(err, ErrProofFileInvalidType) {
			t.Fatalf("err = %v, want ErrProofFileInvalidType", err)
		}
	})

	t.Run("rejects empty file", func(t *testing.T) {
		fh := buildMultipartFileHeader(t, "file", "empty.pdf", []byte{})
		if _, err := storage.ValidateAndSave(1, fh); !errors.Is(err, ErrProofFileEmpty) {
			t.Fatalf("err = %v, want ErrProofFileEmpty", err)
		}
	})

	t.Run("rejects oversized file", func(t *testing.T) {
		smallStorage, _ := NewProofStorage(dir, 128)
		bigPDF := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("A"), 256)...)
		fh := buildMultipartFileHeader(t, "file", "big.pdf", bigPDF)
		if _, err := smallStorage.ValidateAndSave(1, fh); !errors.Is(err, ErrProofFileTooLarge) {
			t.Fatalf("err = %v, want ErrProofFileTooLarge", err)
		}
	})

	t.Run("blocks path traversal on Open", func(t *testing.T) {
		secretPath := filepath.Join(filepath.Dir(dir), "secret.pdf")
		_ = os.WriteFile(secretPath, []byte("%PDF-1.4"), 0o600)
		for _, evil := range []string{"../secret.pdf", `..\secret.pdf`, "/etc/passwd", "bad/file.pdf", "proof.exe"} {
			if _, _, _, err := storage.Open(evil); err == nil {
				t.Fatalf("Open(%q) succeeded, expected rejection", evil)
			}
		}
	})
}
