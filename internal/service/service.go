package service

import (
	"errors"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(data string) (string, error) {
	if len(data) == 0 {
		return "", errors.New("файл пустой")
	}
	isMorse := true
	for _, ch := range data {
		if ch != '.' && ch != '-' && ch != ' ' &&
			ch != '/' && ch != '\n' && ch != '\r' {

			isMorse = false
			break
		}
	}
	var result string
	if isMorse == false {
		result = morse.ToMorse(data)
	} else {
		result = morse.ToText(data)
	}
	return result, nil
}
