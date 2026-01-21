package request

import (
	"errors"
	"http-from-tcp/internal/headers"
)

type Request struct {
	RequestLine RequestLine
	Status      HttpStatus
	Headers     headers.Headers
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.Status != DONE {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return totalBytesParsed + n, err
		}

		totalBytesParsed += n
		if n == 0 {
			break
		}
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.Status {
	case INITIALIZED:
		reqLine, bytesConsumed, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}

		if bytesConsumed == 0 {
			return 0, nil
		}

		r.RequestLine = *reqLine
		r.Status = PARSINGHEADERS

		return bytesConsumed, nil
	case PARSINGHEADERS:
		n, done, err := r.Headers.Parse(data)

		if done {
			r.Status = DONE
		}
		return n, err
	case DONE:
		return 0, errors.New("error: trying to read data in a done state")
	default:
		return 0, errors.New("error: unknow state")
	}
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type HttpStatus int

const (
	INITIALIZED HttpStatus = iota
	DONE
	PARSINGHEADERS
)
