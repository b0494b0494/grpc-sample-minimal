package domain

import (
	"fmt"
	"slices"
	"strings"
)

var supportedOCREngines = []string{"tesseract", "easyocr"}

// ParseOCREngines は OCR_ENGINES の値を解釈する。未指定は tesseract だけ。
func ParseOCREngines(value string) ([]string, error) {
	var engines []string
	for _, name := range strings.Split(value, ",") {
		name = strings.TrimSpace(name)
		if name == "" || slices.Contains(engines, name) {
			continue
		}
		if !slices.Contains(supportedOCREngines, name) {
			return nil, fmt.Errorf("unsupported OCR engine %q", name)
		}
		engines = append(engines, name)
	}
	if len(engines) == 0 {
		return []string{"tesseract"}, nil
	}
	return engines, nil
}
