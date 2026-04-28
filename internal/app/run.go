package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"telchat-go/internal/config"
	"telchat-go/internal/dao"
	"telchat-go/internal/db"
	"telchat-go/internal/httpapi"
	"telchat-go/internal/services"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}

	botSvc := services.NewBotService(cfg.BotToken, cfg.BotUpdateMode)
	expenseDAO := dao.NewExpenseDAO(database)
	botSvc.SetExpenseService(services.NewExpenseService(expenseDAO))
	api := httpapi.NewServer(cfg, database, botSvc)
	router := api.Router()

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 2)
	if cfg.BotUpdateMode == "polling" {
		go func() {
			errCh <- botSvc.Run(ctx)
		}()
	} else {
		log.Printf("bot listener polling disabled; using webhook mode")
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return nil
	case err := <-errCh:
		return err
	}
}
