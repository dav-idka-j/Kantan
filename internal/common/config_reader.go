package common

import "os"

type ConfigReader interface {
	ReadConfig() ([]byte, error)
}

type FileConfigReader struct {
	filePath string
}

func NewFileConfigReader(filePath string) *FileConfigReader {
	return &FileConfigReader{
		filePath: filePath,
	}
}

func (r *FileConfigReader) ReadConfig() ([]byte, error) {
	return os.ReadFile(r.filePath)
}
