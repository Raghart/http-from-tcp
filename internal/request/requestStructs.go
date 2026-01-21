package request

import (
	"errors"
	"fmt"
	"http-from-tcp/internal/headers"
	"strconv"
)

type Request struct {
	RequestLine RequestLine
	Status      HttpStatus
	Headers     headers.Headers
	Body        []byte
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.Status != DONE {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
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
			r.Status = PARSINGBODY
		}
		return n, err
	case PARSINGBODY:
		length, exists := r.Headers.Get("Content-Length")
		if !exists {
			r.Status = DONE
			return len(data), nil
		}
		numLength, err := strconv.Atoi(length)

		fmt.Printf("Content-Length: %v\n", numLength)

		if err != nil {
			return 0, fmt.Errorf("the length of the content is not a valid number: %w", err)
		}

		if numLength == 0 {
			r.Status = DONE
			return 0, nil
		}

		fmt.Printf("data to body: %v\n", string(data))
		r.Body = append(r.Body, data...)
		fmt.Printf("Body: %v\n", string(r.Body))

		if len(r.Body) > numLength {
			return 0, errors.New("error: body is larger than the reported in the Content-Length")
		}

		if len(r.Body) < numLength {
			return len(data), nil
		}

		r.Status = DONE
		fmt.Println("The entire body has been consumed!")
		return len(r.Body), nil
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
	PARSINGBODY
)
