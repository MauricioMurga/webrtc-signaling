package ws

import (
	"context"
	"log/slog"
	"net/http"
)

type Server struct {
	log  *slog.Logger
	addr string
	http *http.Server
}

func NewServer(addr string, handler http.Handler, log *slog.Logger) *Server {
	mux := http.NewServeMux()
	mux.Handle("/ws", handler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return &Server{
		log:  log,
		addr: addr,
		http: &http.Server{
			Addr:    addr,
			Handler: mux,
		},
	}
}

func (s *Server) Start() error {
	s.log.Info("http listening", "addr", s.addr)
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
