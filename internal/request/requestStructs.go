package request

import "errors"

type Request struct {
	RequestLine RequestLine
	Status      HttpStatus
}

func (r *Request) parse(data []byte) (int, error) {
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
		r.Status = DONE

		return bytesConsumed, nil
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
)
