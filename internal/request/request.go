package request

import (
	"errors"
	"io"
	"strings"
	"unicode"
)

const bufferSize int = 8

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize)
	readToIdx := 0
	req := &Request{Status: INITIALIZED}

	for req.Status != DONE {
		if readToIdx == len(buf) {
			newBuff := make([]byte, len(buf)*2)
			copy(newBuff, buf)
			buf = newBuff
		}

		sliceToRead := buf[readToIdx:]
		numBytesRead, err := reader.Read(sliceToRead)
		if err != nil {
			if errors.Is(err, io.EOF) && numBytesRead == 0 {
				req.Status = DONE
				break
			}
			break
		}

		readToIdx += numBytesRead

		numBytesParsed, err := req.parse(buf)
		if err != nil {
			return &Request{}, err
		}

		if numBytesParsed > 0 {
			cleanBuf := make([]byte, len(buf))
			copy(cleanBuf, buf[numBytesParsed:])
			buf = cleanBuf
			readToIdx -= numBytesParsed
		}
	}

	return req, nil
}

func parseRequestLine(httpRequest []byte) (*RequestLine, int, error) {
	requestSlice := strings.Split(string(httpRequest), "\r\n")

	if len(requestSlice) == 1 {
		return nil, 0, nil
	}

	reqLine := strings.Split(requestSlice[0], " ")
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
	}, len(requestSlice[0]), nil
}
