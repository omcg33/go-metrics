package middleware

import (
	"bytes"
	"io"
	"net/http"
)

func readBody(req *http.Request) ([]byte, error) {
	body, err := io.ReadAll(req.Body)

	req.Body.Close()

	if err != nil {
		return nil, err
	}

	req.Body = io.NopCloser(bytes.NewReader(body))

	return body, nil
}
