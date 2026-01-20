package headers

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

type Headers map[string]string

const CRLF string = "\r\n"

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	crlfIdx := bytes.Index(data, []byte(CRLF))
	fmt.Printf("CRLF Index: %v\n", crlfIdx)
	if crlfIdx == -1 {
		return 0, false, nil
	}

	if crlfIdx == 0 {
		return 2, true, nil
	}

	mapSliceData := strings.Fields(string(data[:crlfIdx]))
	fmt.Printf("mapSlice: %v\n", mapSliceData)

	if len(mapSliceData) != 2 {
		return 0, false, errors.New("Invalid Header Format, header must be: 'key: value'")
	}

	mapKey := strings.Trim(mapSliceData[0], ":")
	mapValue := mapSliceData[1]
	fmt.Printf("mapKey: %v, mapValue: %v\n", mapKey, mapValue)
	h[mapKey] = mapValue

	fmt.Println(h)

	return crlfIdx + 2, false, nil
}

func NewHeaders() Headers {
	return make(Headers)
}
