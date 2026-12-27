package main

// @title Toybox API
// @version 1.0
// @description This is the API server for the Toybox application.
// @host localhost:8080
// @BasePath /
// @SecurityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer token for authentication

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	_ "github.com/simesaba80/toybox-back/docs"
	"github.com/simesaba80/toybox-back/internal/di"
	"github.com/simesaba80/toybox-back/internal/infrastructure/config"
)

func main() {
	config.LoadEnv()

	// Wireで依存性を注入してアプリケーションを初期化
	app, cleanup, err := di.InitializeApp()
	if err != nil {
		log.Fatal("Failed to initialize app:", err)
	}
	defer cleanup()

	e := app.Start()

	// OSからの割り込みシグナルをリッスンするコンテキストを作成します。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sc := echo.StartConfig{
		Address:         ":8080",
		GracefulTimeout: 10 * time.Second,
		BeforeServeFunc: func(s *http.Server) error {
			// Echo v5の既定値(30秒)では大容量アセットのアップロードが途中で切断されるため無効にする
			s.ReadTimeout = 0
			s.ReadHeaderTimeout = 30 * time.Second
			return nil
		},
	}
	// シグナルを受信するまでブロックします
	if err := sc.Start(ctx, e); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

	log.Println("Process finished.")
}
