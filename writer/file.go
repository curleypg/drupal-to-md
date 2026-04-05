package writer

import (
	"os"
	"path/filepath"
	"strings"
)

func Write(outputDir string, contentType string, title string, content string) error {
	dir := filepath.Join(outputDir, contentType)
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}

	filename := strings.ToLower(strings.ReplaceAll(title, " ", "-")) + ".md"
	path := filepath.Join(dir, filename)

	return os.WriteFile(path, []byte(content), 0644)
}
