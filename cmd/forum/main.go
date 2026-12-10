package main

import (
	"context"
	"errors"
	"html/template"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/db"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/handler"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/http/middleware"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/repository/sqlite"
	authsvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/auth"
	contentsvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/content"
	reactionsvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/reaction"
	usersvc "01.tomorrow-school.ai/git/amadiuly/forum/internal/service/user"
	"01.tomorrow-school.ai/git/amadiuly/forum/utils"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := utils.Loadenv(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return err
	}
	conn, err := db.NewConnDB(os.Getenv("DB_DSN"))
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := utils.RunMigrator(conn.GetDB(), "./migrations"); err != nil {
		return err
	}
	userRepo, sessionRepo := sqlite.NewUserRepo(conn), sqlite.NewSessionRepo(conn)
	authSvc := authsvc.NewAuthService(sessionRepo, userRepo)
	h := handler.NewHandler(tmpl,
		contentsvc.NewPostService(sqlite.NewPostRepo(conn)),
		contentsvc.NewCommentService(sqlite.NewCommentRepo(conn)),
		contentsvc.NewCategoryService(sqlite.NewCategoryRepo(conn)),
		usersvc.NewUserService(userRepo),
		reactionsvc.NewPostReactionService(sqlite.NewPostReactionRepo(conn)),
		reactionsvc.NewCommentReactionService(sqlite.NewCommentReactionRepo(conn)),
	)
	router := handler.NewRouter(authSvc, h, handler.NewAuthHandler(authSvc, tmpl))
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           middleware.Logger(logger, router),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Cleanup on startup and every hour, and finish the worker before closing the DB.
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		cleanup := func() {
			cleanupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			now := time.Now().UTC()
			if err := sessionRepo.DeleteExpiredSessions(cleanupCtx, now, now.Add(-24*time.Hour)); err != nil && ctx.Err() == nil {
				logger.Error("clean expired sessions", "error", err)
			}
		}
		cleanup()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cleanup()
			}
		}
	}()
	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	logger.Info("server started", "address", server.Addr)
	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-serverErr:
	}
	stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = server.Close()
	}
	<-cleanupDone
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return serveErr
	}
	return shutdownErr
}
