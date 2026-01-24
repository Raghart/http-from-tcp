package headers

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type Headers map[string]string

const CRLF string = "\r\n"

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	crlfIdx := bytes.Index(data, []byte(CRLF))
	if crlfIdx == -1 {
		return 0, false, nil
	}

	if crlfIdx == 0 {
		return 2, true, nil
	}

	mapSliceData := strings.Fields(string(data[:crlfIdx]))

	if len(mapSliceData) != 2 {
		return 0, false, errors.New("Invalid Header Format, header must be: 'key: value'")
	}

	mapKey, err := parseKey(mapSliceData[0])
	if err != nil {
		return 0, false, err
	}
	mapValue := mapSliceData[1]

	if val, exists := h[mapKey]; exists {
		h[mapKey] = fmt.Sprintf("%s, %s", val, mapValue)
	} else {
		h[mapKey] = mapValue
	}

	return crlfIdx + 2, false, nil
}

func (h Headers) Get(key string) (string, bool) {
	parsedKey := strings.ToLower(key)
	value, exists := h[parsedKey]
	return value, exists
}

func (h Headers) Override(key, value string) error {
	parsedKey := strings.ToLower(key)
	if _, exists := h[parsedKey]; !exists {
		return fmt.Errorf("The key trying to override '%s' doesn't exist in the headers", key)
	}

	h[parsedKey] = value
	return nil
}

func (h Headers) AddTrailer(key, value string) {
	h[key] = value
}

func parseKey(key string) (string, error) {
	if !strings.Contains(key, ":") {
		return "", errors.New("Malformatted key, valid key must have a ':' next to it")
	}

	parsedKey := strings.ToLower(strings.Trim(key, ":"))
	tockenChars := []rune{'!', '#', '$', '%', '&', '*', '+', '-', '.', '^', '_', '|', '~'}
	for _, letter := range parsedKey {
		if unicode.IsLetter(letter) {
			continue
		}

		if unicode.IsNumber(letter) {
			continue
		}

		if slices.Contains(tockenChars, letter) {
			continue
		}

		return "", errors.New("Invalid Header, Header must contain only letters, numbers and special characters")
	}

	return parsedKey, nil
}

func NewHeaders() Headers {
	return make(Headers)
}
