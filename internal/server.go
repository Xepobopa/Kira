package internal

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

const (
	doneTaskRetention       = 24 * time.Hour
	doneTaskCleanupInterval = time.Hour
)

// Run opens the database, migrates its schema, and serves HTTP until cancellation.
func Run(ctx context.Context, cfg Config) error {
	dbCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	db, err := OpenDatabase(dbCtx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer db.Close()

	ownerCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	_, err = db.EnsureUser(ownerCtx, cfg.TelegramUserID)
	cancel()
	if err != nil {
		return fmt.Errorf("initialize owner user: %w", err)
	}

	cleanupDoneTasks(ctx, db, doneTaskRetention)
	cleanupCtx, stopCleanup := context.WithCancel(ctx)
	var cleanupWG sync.WaitGroup
	cleanupWG.Add(1)
	go func() {
		defer cleanupWG.Done()
		runDoneTaskCleanup(cleanupCtx, db, doneTaskCleanupInterval, doneTaskRetention)
	}()

	users := NewUsersService(db, cfg.TelegramUserID)
	tasks := NewTasksService(db, users)
	notes := NewNotesService(db, users)
	err = serve(ctx, newServer(":"+cfg.Port, users, tasks, notes))
	stopCleanup()
	cleanupWG.Wait()
	return err
}

func runDoneTaskCleanup(ctx context.Context, db *Database, interval, retention time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanupDoneTasks(ctx, db, retention)
		}
	}
}

func cleanupDoneTasks(ctx context.Context, db *Database, retention time.Duration) {
	cleanupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if _, err := db.DeleteExpiredDoneTasks(cleanupCtx, time.Now().UTC().Add(-retention)); err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("clean up expired done tasks: %v", err)
	}
}

func newServer(addr string, users *UsersService, tasks *TasksService, notes *NotesService) *http.Server {
	mux := http.NewServeMux()
	registerRoutes(mux, users, tasks, notes)

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// serve runs srv until it fails or ctx is cancelled, then shuts it down gracefully.
func serve(ctx context.Context, srv *http.Server) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return shutdown(srv)
	}
}

// shutdown gives in-flight requests up to 10s to finish. It uses a fresh
// context because ctx is already cancelled at this point.
func shutdown(srv *http.Server) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
