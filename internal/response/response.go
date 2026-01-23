package response

import (
	"http-from-tcp/internal/request"
)

type StatusCode int

type Handler func(w *Writer, req *request.Request)

const (
	OK          StatusCode = 200
	BadRequest  StatusCode = 400
	ServerError StatusCode = 500
)
