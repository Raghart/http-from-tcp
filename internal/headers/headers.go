package headers

import (
	"bytes"
	"errors"
	"strings"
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

	mapKey := strings.Trim(mapSliceData[0], ":")
	mapValue := mapSliceData[1]
	h[mapKey] = mapValue

	return crlfIdx + 2, false, nil
}

func NewHeaders() Headers {
	return make(Headers)
}
