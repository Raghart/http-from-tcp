package request

import "io"

func RequestFromReader(reader io.Reader) (*Request, error) {
	return &Request{}, nil
}

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}
