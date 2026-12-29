package middlewares

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/sapiderman/seed-go/internal/config"
	contextkeys "github.com/sapiderman/seed-go/internal/contextKeys"
)

// ContextStart begin all requests with a x-request-id
func ContextStart(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		if ctx == nil {
			t := time.Duration(config.C.Server.RequestTimeout)
			ctxNew, cancelFn := context.WithTimeout(context.Background(), t*time.Second)
			defer cancelFn()
			ctx = ctxNew // this is a bit ugly due to := scope
		}

		reqID := r.Header.Get("x-request-id")
		if len(reqID) == 0 {
			b := make([]byte, 8)
			_, _ = rand.Read(b) // crypto/rand.Read never fails
			reqID = hex.EncodeToString(b)
		}
		newContext := context.WithValue(ctx, contextkeys.XRequestID, reqID)
		next.ServeHTTP(w, r.WithContext(newContext))
	})
}
