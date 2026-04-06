package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertTo(dataByte []byte) ([]byte, error) {
	dataStr := strings.TrimSpace(string(dataByte))
	if dataStr == "" {
		return nil, errors.New("empty data")
	}
	var convertData string
	if strings.Trim(dataStr, ".-/ ") == "" {
		convertData = morse.ToText(dataStr)
	} else {
		convertData = morse.ToMorse(dataStr)
	}

	return []byte(convertData), nil
}
