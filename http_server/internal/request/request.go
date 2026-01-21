package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/tolgap/boot.dev/http_server/internal/headers"
)

type parserState int

const (
	stateInitialized parserState = iota
	stateParsingHeaders
	stateDone
)

const bufferSize = 8
const crlf = "\r\n"

type Request struct {
	state       parserState
	RequestLine RequestLine
	Headers     headers.Headers
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func (r *Request) parse(data []byte) (int, error) {
	return r.parseSingleLine(data)
}

func (r *Request) parseSingleLine(data []byte) (int, error) {
	switch r.state {
	case stateInitialized:
		reqLine, bytesRead, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}

		if bytesRead == 0 {
			return 0, nil
		}

		r.RequestLine = *reqLine
		r.state = stateParsingHeaders
		return bytesRead, nil
	case stateParsingHeaders:
		bytesRead, done, err := r.Headers.Parse(data)
		fmt.Printf("done: %v, err: %v\n", done, err)

		if err != nil {
			return 0, err
		}

		if done {
			r.state = stateDone
		}

		return bytesRead, nil
	case stateDone:
		return 0, fmt.Errorf("request already parsed")
	default:
		return 0, fmt.Errorf("unknown parse state: %v", r)
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize)
	readToIndex := 0

	req := &Request{
		state:   stateInitialized,
		Headers: headers.NewHeaders(),
	}

	for req.state != stateDone {
		if readToIndex >= len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		bytesRead, err := reader.Read(buf[readToIndex:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				req.state = stateDone
				break
			}
			return nil, err
		}

		readToIndex += bytesRead
		bytesParsed, err := req.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[bytesParsed:])
		readToIndex -= bytesParsed
	}

	return req, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	i := bytes.Index(data, []byte(crlf))
	if i == -1 {
		return nil, 0, nil
	}

	reqLineText := string(data[:i])
	reqLineParts := strings.Split(reqLineText, " ")
	if len(reqLineParts) != 3 {
		return nil, 0, fmt.Errorf("invalid request-line: %s", reqLineText)
	}

	method := reqLineParts[0]
	target := reqLineParts[1]
	httpLine := reqLineParts[2]

	if !slices.Contains([]string{"GET", "POST", "PUT", "DELETE"}, method) {
		return nil, 0, fmt.Errorf("invalid HTTP method: %s", method)
	}

	httpVersion := strings.Split(httpLine, "/")[1]
	if httpVersion != "1.1" {
		return nil, 0, fmt.Errorf("invalid HTTP version: %s", httpLine)
	}

	reqLine := &RequestLine{
		HttpVersion:   httpVersion,
		Method:        method,
		RequestTarget: target,
	}

	// add 2 to index for CRLF
	return reqLine, i + 2, nil
}
