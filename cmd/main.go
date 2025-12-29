package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MauricioMurga/webrtc-signaling/internal/infra/config"
	"github.com/MauricioMurga/webrtc-signaling/internal/infra/logger"
	"github.com/MauricioMurga/webrtc-signaling/internal/service/rooms"
	ws "github.com/MauricioMurga/webrtc-signaling/internal/transport/ws"
)

func main() {
	cfg := config.Load()

	log := logger.New(cfg.LogLevel)
	log.Info("starting signaling server", "addr", cfg.HTTP.Addr)

	roomManager := rooms.NewManager(log)

	wsHandler := ws.NewHandler(log, roomManager)

	srv := ws.NewServer(cfg.HTTP.Addr, wsHandler, log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Error("server start failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown failed", "err", err)
	}
	log.Info("bye")
}
