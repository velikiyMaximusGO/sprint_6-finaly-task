package service

import (
	"errors"
	"strings"

	m "github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Determine(str string) (string, error) {

	str = strings.TrimSpace(str)

	if str == "" {
		return str, errors.New("The string cannot be empty")
	}

	f := true

	for _, value := range str {
		if value != '.' && value != '-' && value != ' ' && value != '/' {
			f = false
		}
	}

	if f {
		return m.ToText(str), nil
	}
	return m.ToMorse(str), nil
}
