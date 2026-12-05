package services

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const defaultProofMaxBytes int64 = 5 * 1024 * 1024

var (
	ErrProofFileTooLarge     = errors.New("proof file exceeds the maximum allowed size")
	ErrProofFileEmpty        = errors.New("proof file must not be empty")
	ErrProofFileInvalidType  = errors.New("proof file must be a valid PDF, JPG, or PNG file")
	ErrProofFileNotFound     = errors.New("proof file not found")
	safeStoredProofNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.(pdf|jpg|jpeg|png)$`)
)

type ProofStorage struct {
	baseDir  string
	maxBytes int64
}

func NewProofStorage(baseDir string, maxBytes int64) (*ProofStorage, error) {
	cleaned := strings.TrimSpace(baseDir)
	if cleaned == "" {
		cleaned = "data/proofs"
	}
	absDir, err := filepath.Abs(cleaned)
	if err != nil {
		return nil, fmt.Errorf("resolve proof storage directory: %w", err)
	}
	if maxBytes <= 0 {
		maxBytes = defaultProofMaxBytes
	}
	return &ProofStorage{baseDir: absDir, maxBytes: maxBytes}, nil
}

func (s *ProofStorage) MaxBytes() int64 {
	return s.maxBytes
}

// ValidateAndSave validates file extension, size, and binary magic/MIME signature,
// then saves the file under a server-generated random filename inside baseDir.
func (s *ProofStorage) ValidateAndSave(enrollmentID uint64, header *multipart.FileHeader) (string, error) {
	if header == nil || enrollmentID == 0 {
		return "", ErrProofFileEmpty
	}
	if header.Size == 0 {
		return "", ErrProofFileEmpty
	}
	if header.Size > s.maxBytes {
		return "", ErrProofFileTooLarge
	}

	ext := strings.ToLower(filepath.Ext(filepath.Base(header.Filename)))
	canonicalExt, ok := canonicalProofExtension(ext)
	if !ok {
		return "", ErrProofFileInvalidType
	}

	src, err := header.Open()
	if err != nil {
		return "", fmt.Errorf("open uploaded proof: %w", err)
	}
	defer src.Close()

	limited := io.LimitReader(src, s.maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read uploaded proof: %w", err)
	}
	if len(data) == 0 {
		return "", ErrProofFileEmpty
	}
	if int64(len(data)) > s.maxBytes {
		return "", ErrProofFileTooLarge
	}

	if !matchesMagicAndMIME(canonicalExt, data) {
		return "", ErrProofFileInvalidType
	}

	if err := os.MkdirAll(s.baseDir, 0o750); err != nil {
		return "", fmt.Errorf("ensure proof directory: %w", err)
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate safe filename: %w", err)
	}
	safeName := fmt.Sprintf("proof_enr%d_%s%s", enrollmentID, hex.EncodeToString(randomBytes), canonicalExt)
	targetPath, err := s.resolveSafePath(safeName)
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(targetPath, data, 0o640); err != nil {
		return "", fmt.Errorf("write proof file: %w", err)
	}
	return safeName, nil
}

// Delete removes a stored proof file cleanly (used to roll back orphaned uploads on DB errors).
func (s *ProofStorage) Delete(storedName string) {
	targetPath, err := s.resolveSafePath(storedName)
	if err != nil {
		return
	}
	_ = os.Remove(targetPath)
}

// Open resolves a stored server filename safely inside baseDir and returns its path and MIME type.
func (s *ProofStorage) Open(storedName string) (absPath string, contentType string, downloadName string, err error) {
	targetPath, err := s.resolveSafePath(storedName)
	if err != nil {
		return "", "", "", ErrProofFileNotFound
	}
	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		return "", "", "", ErrProofFileNotFound
	}
	ext := strings.ToLower(filepath.Ext(targetPath))
	switch ext {
	case ".pdf":
		contentType = "application/pdf"
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	default:
		return "", "", "", ErrProofFileInvalidType
	}
	return targetPath, contentType, filepath.Base(targetPath), nil
}

func (s *ProofStorage) resolveSafePath(storedName string) (string, error) {
	trimmed := strings.TrimSpace(storedName)
	if !safeStoredProofNameRegex.MatchString(trimmed) {
		return "", ErrProofFileNotFound
	}
	joined := filepath.Join(s.baseDir, trimmed)
	absTarget, err := filepath.Abs(joined)
	if err != nil {
		return "", ErrProofFileNotFound
	}
	rel, err := filepath.Rel(s.baseDir, absTarget)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", ErrProofFileNotFound
	}
	return absTarget, nil
}

func canonicalProofExtension(ext string) (string, bool) {
	switch ext {
	case ".pdf":
		return ".pdf", true
	case ".jpg", ".jpeg":
		return ".jpg", true
	case ".png":
		return ".png", true
	default:
		return "", false
	}
}

func matchesMagicAndMIME(canonicalExt string, data []byte) bool {
	detected := http.DetectContentType(data)
	switch canonicalExt {
	case ".pdf":
		return bytes.HasPrefix(data, []byte("%PDF-")) && detected == "application/pdf"
	case ".jpg":
		return len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF && detected == "image/jpeg"
	case ".png":
		pngMagic := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}
		return bytes.HasPrefix(data, pngMagic) && detected == "image/png"
	default:
		return false
	}
}
