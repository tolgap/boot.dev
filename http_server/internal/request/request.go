package request

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	rawReq, err := io.ReadAll(reader)
	if err != nil {
		return &Request{}, err
	}

	requestLine, err := parseRequestLine(string(rawReq))
	if err != nil {
		return &Request{}, err
	}

	request := Request{
		RequestLine: *requestLine,
	}

	return &request, nil
}

func parseRequestLine(req string) (*RequestLine, error) {
	reqLines := strings.Split(req, "\r\n")
	if len(reqLines) == 0 {
		return &RequestLine{}, fmt.Errorf("request has no request-line")
	}

	reqLine := reqLines[0]
	reqLineParts := strings.Split(reqLine, " ")
	if len(reqLineParts) != 3 {
		return &RequestLine{}, fmt.Errorf("invalid request-line: %s", reqLine)
	}

	method := reqLineParts[0]
	target := reqLineParts[1]
	httpLine := reqLineParts[2]

	if !slices.Contains([]string{"GET", "POST", "PUT", "DELETE"}, method) {
		return &RequestLine{}, fmt.Errorf("invalid HTTP method: %s", method)
	}

	httpVersion := strings.Split(httpLine, "/")[1]
	if httpVersion != "1.1" {
		return &RequestLine{}, fmt.Errorf("invalid HTTP version: %s", httpLine)
	}

	requestLine := RequestLine{
		HttpVersion:   httpVersion,
		Method:        method,
		RequestTarget: target,
	}

	return &requestLine, nil
}
