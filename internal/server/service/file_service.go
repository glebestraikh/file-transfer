package service

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"custom-file-transfer-protocol/internal/server/model"
)

const (
	uploadDir         = "uploads"         // директория для загрузок
	maxFileSize       = 1_000_000_000_000 // 1 TB
	maxFileNameLength = 4096              // 4096 bytes
)

// FileService управляет файлами на сервере
type FileService struct {
	mu          sync.Mutex
	activeFiles map[string]bool // имя файла -> занят ли
}

func NewFileService() *FileService {
	// Создаём директорию для загрузок
	if err := os.MkdirAll(uploadDir, 0755); err != nil && !os.IsExist(err) {
		panic(fmt.Sprintf("Failed to create upload directory: %v", err))
	}

	return &FileService{
		activeFiles: make(map[string]bool),
	}
}

// ValidateFileInfo проверяет корректность метаданных файла
func (s *FileService) ValidateFileInfo(info model.FileInfo) error {
	if len(info.Name) == 0 {
		return fmt.Errorf("file name is empty")
	}
	if len(info.Name) > maxFileNameLength {
		return fmt.Errorf("file name exceeds %d bytes", maxFileNameLength)
	}
	if info.Size < 0 {
		return fmt.Errorf("file size is negative")
	}
	if info.Size > maxFileSize {
		return fmt.Errorf("file size exceeds 1 TB")
	}

	// Проверяем, что имя не содержит путь (защита от path traversal)
	if filepath.Base(info.Name) != info.Name {
		return fmt.Errorf("file name contains path separators")
	}

	return nil
}

// ReserveFileName резервирует имя файла для передачи.
// Если файл с таким именем уже передаётся, возвращает новое уникальное имя.
func (s *FileService) ReserveFileName(originalName string) (finalName string, renamed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Проверяем, свободно ли оригинальное имя
	if !s.activeFiles[originalName] && !s.fileExists(originalName) {
		s.activeFiles[originalName] = true
		return originalName, false
	}

	// Генерируем уникальное имя
	finalName = s.generateUniqueName(originalName)
	s.activeFiles[finalName] = true
	return finalName, true
}

// ReleaseFileName освобождает зарезервированное имя
func (s *FileService) ReleaseFileName(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.activeFiles, name)
}

// CreateFile создаёт пустой файл для записи
func (s *FileService) CreateFile(name string) (string, error) {
	path := filepath.Join(uploadDir, name)
	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}

	err = file.Close()
	if err != nil {
		return "", fmt.Errorf("failed to close file: %w", err)
	}

	return path, nil
}

// DeleteFile удаляет файл
func (s *FileService) DeleteFile(path string) error {
	return os.Remove(path)
}

// fileExists проверяет существование файла на диске
func (s *FileService) fileExists(name string) bool {
	_, err := os.Stat(name)
	if os.IsNotExist(err) {
		return false
	}
	return err == nil
}

// generateUniqueName создаёт уникальное имя файла путём добавления суффикса
func (s *FileService) generateUniqueName(original string) string {
	ext := filepath.Ext(original)
	base := original[:len(original)-len(ext)]

	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s_(%d)%s", base, i, ext)
		if !s.activeFiles[candidate] && !s.fileExists(candidate) {
			return candidate
		}
	}
}
