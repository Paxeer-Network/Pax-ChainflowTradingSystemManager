package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/chainflow/systemmanager/pkg/errors"
	"github.com/rs/zerolog/log"
)

// Recovery middleware recovers from panics and returns 500
func Recovery() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Error().
						Str("method", r.Method).
						Str("path", r.URL.Path).
						Interface("panic", err).
						Str("stack", string(debug.Stack())).
						Msg("panic recovered")

					problem := errors.NewInternalError("internal server error")
					problem.Instance = r.URL.Path
					respondWithProblem(w, problem)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
