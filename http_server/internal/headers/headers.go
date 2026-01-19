package headers

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

type Headers map[string]string

const crlf = "\r\n"

func NewHeaders() Headers {
	return map[string]string{}
}

func (h Headers) Parse(data []byte) (bytesRead int, done bool, err error) {
	i := bytes.Index(data, []byte(crlf))
	if i == -1 {
		return 0, false, nil
	}

	if i == 0 {
		// CRLF ending found, consumed 2 characters
		return 2, true, nil
	}

	headerLineText := string(data[:i])

	separatorIndex := strings.Index(headerLineText, ":")
	if separatorIndex == -1 {
		return 0, false, fmt.Errorf("invalid header: %s", headerLineText)
	}

	headerKey := headerLineText[:separatorIndex]
	headerValue := headerLineText[separatorIndex+1 : i]
	if strings.HasSuffix(headerKey, " ") {
		return 0, false, fmt.Errorf("invalid whitespace in header: %s", headerLineText)
	}

	headerKey = strings.ReplaceAll(headerKey, " ", "")
	headerValue = strings.ReplaceAll(headerValue, " ", "")

	allowedSpecialChars := []rune{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}
	for _, c := range headerKey {
		if !((c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			slices.Contains(allowedSpecialChars, c)) {
			return 0, false, fmt.Errorf("invalid character in header key: %s", headerKey)
		}
	}

	h.Set(headerKey, headerValue)

	// We add 2 to the bytes read for the \r\n of a header line
	return i + 2, false, nil
}

func (h Headers) Set(key, value string) {
	key = strings.ToLower(key)
	existingValue, ok := h[key]
	if ok {
		h[key] = existingValue + ", " + value
		return
	}

	h[key] = value
}
