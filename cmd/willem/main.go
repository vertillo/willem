package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"willem/internal/audio"
	"willem/internal/changes"
	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/providers"
	"willem/internal/reset"
	"willem/internal/store"
	"willem/internal/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			if attr.Key == slog.TimeKey {
				attr.Key = "timestamp"
			}
			return attr
		},
	})))
	if err := run(); err != nil {
		slog.Error("willem stopped", "event", "service_exit", "outcome", "failed", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	switch {
	case len(os.Args) == 2 && os.Args[1] == "hash-password":
		input, err := io.ReadAll(io.LimitReader(os.Stdin, 1027))
		if err != nil {
			return err
		}
		hash, err := web.HashPassword(strings.TrimSuffix(strings.TrimSuffix(string(input), "\n"), "\r"))
		if err != nil {
			return err
		}
		_, err = io.WriteString(os.Stdout, hash+"\n")
		return err
	case len(os.Args) != 1:
		return errors.New("usage: willem [hash-password]")
	}
	address := os.Getenv("WILLEM_LISTEN")
	if address == "" {
		address = "127.0.0.1:1847"
	}
	local := os.Getenv("WILLEM_INSECURE_LOOPBACK") == "1"
	if local {
		host, _, err := net.SplitHostPort(address)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			return errors.New("insecure development mode requires a loopback listener")
		}
	}
	roots := library.Roots{Inbox: os.Getenv("WILLEM_INBOX"), Library: os.Getenv("WILLEM_LIBRARY"), Data: os.Getenv("WILLEM_DATA")}
	if err := library.ValidateRoots(roots); err != nil {
		return err
	}
	if err := library.CleanupUploads(roots.Inbox); err != nil {
		slog.Warn("could not clean interrupted Inbox uploads", "event", "upload_cleanup", "error", err)
	}
	scratch := filepath.Join(roots.Data, "tmp")
	managedScratch := os.Getenv("TMPDIR") == scratch
	if managedScratch {
		if err := os.MkdirAll(scratch, 0o700); err != nil {
			return err
		}
	}
	index, err := store.OpenWithRoots(filepath.Join(roots.Data, "willem.db"), roots)
	if err != nil {
		return err
	}
	defer index.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	gate := make(chan struct{}, 1)
	covers := audio.CoverStore{Dir: filepath.Join(roots.Data, "covers")}
	engine := &changes.Engine{Roots: roots, Store: index, Covers: covers}
	worker := &changes.Worker{Engine: engine, Context: ctx, Gate: gate, SetStatus: index.SetJobStatus}
	jobManager := jobs.New(ctx, index, func(ctx context.Context, root string, markRunning func() error) error {
		select {
		case gate <- struct{}{}:
			defer func() { <-gate }()
		case <-ctx.Done():
			return ctx.Err()
		}
		pending, err := index.PendingFileOperation(ctx)
		if err != nil {
			return err
		}
		if pending {
			return jobs.ErrScanWaiting
		}
		if err := markRunning(); err != nil {
			return err
		}
		return library.ScanRoot(ctx, roots, index, audio.Probe, root)
	})
	var identify jobs.FingerprintLookup
	if key := os.Getenv("ACOUSTID_APP_KEY"); key != "" {
		client := providers.NewAcoustID(providers.NewClient(&http.Client{}), key)
		identify = func(ctx context.Context, track library.Track) ([]providers.Candidate, error) {
			file, err := library.OpenAudio(ctx, roots, track)
			if err != nil {
				return nil, err
			}
			defer file.Close()
			fingerprint, err := audio.CalcFingerprint(ctx, file)
			if err != nil {
				return nil, err
			}
			return client.Lookup(ctx, fingerprint)
		}
	}
	search := jobs.NewSearch(ctx, index, providers.Configured(os.Getenv), identify)
	resetManager, err := reset.New(ctx, index, jobManager, gate, func() error {
		return reset.CleanArtifacts(roots.Data)
	})
	if err != nil {
		return err
	}
	handler, err := web.New(web.Config{
		Reset:                 resetManager,
		Origin:                os.Getenv("WILLEM_ORIGIN"),
		RemoteOrigin:          os.Getenv("WILLEM_REMOTE_ORIGIN"),
		Password:              os.Getenv("WILLEM_PASSWORD"),
		PasswordHash:          os.Getenv("WILLEM_PASSWORD_HASH"),
		AllowInsecureLoopback: local || os.Getenv("WILLEM_PUBLISHED_LOOPBACK") == "1",
		Library:               index,
		Jobs:                  index,
		Notifications:         index,
		Scanner:               jobManager,
		UploadGate:            gate,
		Search:                search,
		SearchIndex:           index,
		Roots:                 roots,
		ChangeIndex:           index,
		ChangeWorker:          worker,
		History:               index,
		Covers:                covers,
	})
	if err != nil {
		return err
	}
	server := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	resetState, err := resetManager.State(ctx)
	if err != nil {
		_ = listener.Close()
		return err
	}
	if !resetState.Pending() {
		if recoverErr := engine.Recover(ctx); recoverErr != nil {
			slog.Warn("file operation recovery requires attention", "event", "startup_recovery", "outcome", "paused")
		}
	}
	resetHandled, err := resetManager.Recover(ctx)
	if err != nil {
		_ = listener.Close()
		return err
	}
	if !resetHandled {
		if _, scanErr := jobManager.StartInitialScan(ctx); scanErr != nil {
			slog.Warn("could not queue initial library scan", "event", "scan_start", "outcome", "failed")
		}
	}
	if !resetState.Pending() {
		if resumeErr := search.Resume(ctx); resumeErr != nil {
			slog.Warn("could not resume metadata search", "event", "search_resume", "outcome", "failed")
		}
	}
	var maintenanceDone = make(chan struct{})
	go func() {
		defer close(maintenanceDone)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for ctx.Err() == nil {
			if !resetManager.Pending() {
				if err := index.PruneSearchCache(ctx, time.Now().Add(-24*time.Hour)); err != nil && ctx.Err() == nil {
					slog.Warn("search cache cleanup failed", "event", "cache_cleanup", "outcome", "failed")
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	serverResult := make(chan error, 1)
	go func() { serverResult <- server.Serve(listener) }()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = server.Shutdown(shutdown)
	case err = <-serverResult:
		stop()
	}
	<-maintenanceDone
	resetManager.Wait()
	jobManager.Wait()
	search.Wait()
	worker.Wait()
	return err
}
