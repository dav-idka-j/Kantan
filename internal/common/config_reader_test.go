package common

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileConfigReader(t *testing.T) {
	t.Run("successfully reads file contents", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "config.json")
		expectedContent := []byte(`{"feeds": []}`)

		if err := os.WriteFile(filePath, expectedContent, 0644); err != nil {
			t.Fatalf("failed to write temp file: %v", err)
		}

		reader := NewFileConfigReader(filePath)
		data, err := reader.ReadConfig()
		if err != nil {
			t.Fatalf("ReadConfig() unexpected error: %v", err)
		}
		if string(data) != string(expectedContent) {
			t.Errorf("ReadConfig() = %q; want %q", string(data), string(expectedContent))
		}
	})

	t.Run("returns error when file does not exist", func(t *testing.T) {
		reader := NewFileConfigReader("non-existent-config-file.json")
		data, err := reader.ReadConfig()
		if err == nil {
			t.Fatal("ReadConfig() error = nil; want an error")
		}
		if data != nil {
			t.Errorf("ReadConfig() data = %v; want nil", data)
		}
	})
}
