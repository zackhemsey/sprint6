package service

import (
	"strings"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoDetectAndConvert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	if isMorseCode(trimmed) {
		return morse.ToText(trimmed), nil
	}
	return morse.ToMorse(trimmed), nil
}
func isMorseCode(s string) bool {
	temp := s

	temp = strings.ReplaceAll(temp, ".", "")
	temp = strings.ReplaceAll(temp, "-", "")
	temp = strings.ReplaceAll(temp, "/", "")
	temp = strings.ReplaceAll(temp, " ", "")
	temp = strings.ReplaceAll(temp, "\n", "")
	temp = strings.ReplaceAll(temp, "\r", "")
	temp = strings.ReplaceAll(temp, "\t", "")
	return temp == ""
}
