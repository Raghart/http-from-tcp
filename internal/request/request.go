package request

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

func RequestFromReader(reader io.Reader) (*Request, error) {
	byteSlice, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("error while trying to read the reader: %v", err)
	}

	reqLine, err := parseRequestLine(string(byteSlice))
	if err != nil {
		return &Request{}, fmt.Errorf("Problem while trying to parse the request line: %v", err)
	}

	return &Request{
		RequestLine: reqLine,
	}, nil
}

func parseRequestLine(httpRequest string) (RequestLine, error) {
	requestSlice := strings.Split(httpRequest, "\r\n")
	reqLine := strings.Split(requestSlice[0], " ")
	if len(reqLine) != 3 {
		return RequestLine{}, errors.New("Invalid number of parts in request line")
	}

	for _, letter := range reqLine[0] {
		if unicode.IsLower(letter) {
			return RequestLine{}, errors.New("Invalid Method format, all letters must be in Uppercase")
		}
	}

	if reqLine[2] != "HTTP/1.1" {
		return RequestLine{}, errors.New("Invalid HTTP version format, we are exclusively working with 1.1")
	}

	return RequestLine{
		Method:        reqLine[0],
		RequestTarget: reqLine[1],
		HttpVersion:   strings.Trim(reqLine[2], "HTTP/"),
	}, nil
}

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}
