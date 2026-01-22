package request

import (
	"bytes"
	"errors"
	"fmt"
	"http-from-tcp/internal/headers"
	"io"
	"strings"
	"unicode"
)

const bufferSize int = 8

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize)
	readToIdx := 0
	req := &Request{Status: INITIALIZED, Headers: headers.NewHeaders(), Body: []byte{}}

	for req.Status != DONE {
		if readToIdx >= len(buf) {
			newBuff := make([]byte, len(buf)*3)
			copy(newBuff, buf)
			buf = newBuff
		}

		numBytesRead, err := reader.Read(buf[readToIdx:])
		if err != nil {
			if errors.Is(err, io.EOF) && numBytesRead == 0 {
				if req.Status != DONE {
					return nil, fmt.Errorf("Malformatted request, the file has read %v and has reached the end of the file, remember to close headers with crlf", numBytesRead)
				}
				break
			}
			return nil, err
		}

		readToIdx += numBytesRead

		numBytesParsed, err := req.parse(buf[:readToIdx])
		if err != nil {
			return &Request{}, err
		}

		copy(buf, buf[numBytesParsed:])
		readToIdx -= numBytesParsed
	}
	return req, nil
}

const CRLF = "\r\n"

func parseRequestLine(httpRequest []byte) (*RequestLine, int, error) {
	crlfIdx := bytes.Index(httpRequest, []byte(CRLF))

	if crlfIdx == -1 {
		return nil, 0, nil
	}
	reqLineText := string(httpRequest[:crlfIdx])

	reqLine := strings.Split(reqLineText, " ")
	if len(reqLine) != 3 {
		return &RequestLine{}, 0, errors.New("Invalid number of parts in request line")
	}

	for _, letter := range reqLine[0] {
		if unicode.IsLower(letter) {
			return &RequestLine{}, 0, errors.New("Invalid Method format, all letters must be in Uppercase")
		}
	}

	if reqLine[2] != "HTTP/1.1" {
		return &RequestLine{}, 0, errors.New("Invalid HTTP version format, we are exclusively working with 1.1")
	}

	return &RequestLine{
		Method:        reqLine[0],
		RequestTarget: reqLine[1],
		HttpVersion:   strings.Trim(reqLine[2], "HTTP/"),
	}, crlfIdx + 2, nil
}
