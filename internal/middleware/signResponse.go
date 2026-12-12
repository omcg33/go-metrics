package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
)

type hashResponseWriter struct {
	http.ResponseWriter
	body       bytes.Buffer
	statusCode int
}

func (w *hashResponseWriter) WriteHeader(code int) {
	w.statusCode = code
}
func (w *hashResponseWriter) Write(b []byte) (int, error) {
	return w.body.Write(b)
}

func SignResponse(key string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(key) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			hw := &hashResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}
			next.ServeHTTP(hw, r)

			h := hmac.New(sha256.New, []byte(key))
			h.Write(hw.body.Bytes())
			w.Header().Set("HashSHA256", hex.EncodeToString(h.Sum(nil)))
			w.WriteHeader(hw.statusCode)
			w.Write(hw.body.Bytes())
		})
	}
}
