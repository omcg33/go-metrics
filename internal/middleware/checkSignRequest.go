package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
)

func CheckSignRequest(key string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(key) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			incomingHash := r.Header.Get("HashSHA256")

			if len(incomingHash) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			body, err := readBody(r)

			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			h := hmac.New(sha256.New, []byte(key))
			h.Write(body)
			sum := h.Sum(nil)
			hash := hex.EncodeToString(sum[:])

			if incomingHash != hash {
				http.Error(w, "Wrong data sign", http.StatusBadRequest)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
