package main

import (
	"http-from-tcp/internal/request"
	"http-from-tcp/internal/response"
)

func handle400(res *response.Writer, req *request.Request) {
	res.WriteStatusLine(response.BadRequest)
	headers := response.GetDefaultHeaders(len(badRequestHTML))
	headers.Override("Content-Type", "text/html")
	res.WriteHeaders(headers)
	res.WriteBody([]byte(badRequestHTML))
}

func handle500(res *response.Writer, req *request.Request) {
	res.WriteStatusLine(response.ServerError)
	headers := response.GetDefaultHeaders(len(badServerHTML))
	headers.Override("Content-Type", "text/html")
	res.WriteHeaders(headers)
	res.WriteBody([]byte(badServerHTML))
}

func handle200(res *response.Writer, req *request.Request) {
	res.WriteStatusLine(response.OK)
	headers := response.GetDefaultHeaders(len(goodResponseHTML))
	headers.Override("Content-Type", "text/html")
	res.WriteHeaders(headers)
	res.WriteBody([]byte(goodResponseHTML))
}
