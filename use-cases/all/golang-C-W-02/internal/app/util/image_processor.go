package util

import (
	"fmt"
	"path/filepath"

	"github.com/example/golang-path-traversal-2/internal/app/model"
)

func GetTransformDimensions(preset string) (int, int, error) {
	dims, ok := model.TransformPresets[preset]
	if !ok {
		return 0, 0, fmt.Errorf("不支持的变换预设: %s", preset)
	}
	return dims[0], dims[1], nil
}

func ValidateTransformPreset(preset string) error {
	if _, ok := model.TransformPresets[preset]; !ok {
		return fmt.Errorf("不支持的图片变换预设: %s，允许值: thumbnail_sm, thumbnail_md, thumbnail_lg, preview, full", preset)
	}
	return nil
}

func BuildProcessedFilePath(baseDir string, fileID uint, preset string) string {
	return filepath.Join(baseDir, "processed", fmt.Sprintf("%d_%s.jpg", fileID, preset))
}
