package webhook

import (
	"context"
	"net/http"
	"time"
)

type HandlerFunc func(ctx context.Context, r *http.Request) (any, error)

type Server struct {
	mux     *http.ServeMux
	timeout time.Duration
}

func NewServer() *Server {
	return &Server{
		mux:     http.NewServeMux(),
		timeout: 10 * time.Second,
	}
}

func (s *Server) Register(path string, handler HandlerFunc) {
	s.mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
		defer cancel()

		resp, err := handler(ctx, r)
		if err != nil {
			WriteError(w, err)
			return
		}

		WriteSuccess(w, resp)
	})
}

func (s *Server) Handler() http.Handler {
	return s.mux
}
