package agent

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"resty.dev/v3"
)

func signMiddleware(key string) resty.RequestMiddleware {
	return func(client *resty.Client, r *resty.Request) error {
		if len(key) == 0 {
			return nil
		}

		req := r.RawRequest

		if req == nil || req.Body == nil {
			return nil
		}

		body, err := readBody(req)

		if err != nil {
			return err
		}

		h := hmac.New(sha256.New, []byte(key))
		h.Write(body)
		sum := h.Sum(nil)

		req.Header.Set("HashSHA256", hex.EncodeToString(sum[:]))

		return nil
	}
}
