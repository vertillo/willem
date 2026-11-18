package main

import (
	"context"
	"errors"
	"io"
	"log"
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
	"willem/internal/store"
	"willem/internal/web"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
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
	index, err := store.Open(filepath.Join(roots.Data, "willem.db"))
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
	jobManager := jobs.New(ctx, index, func(ctx context.Context) error {
		select {
		case gate <- struct{}{}:
			defer func() { <-gate }()
		case <-ctx.Done():
			return ctx.Err()
		}
		active, err := index.ActiveBatches(ctx)
		if err != nil {
			return err
		}
		if len(active) > 0 {
			return changes.ErrWorkerBusy
		}
		return library.Scan(ctx, roots, index, audio.Probe)
	})
	var identify jobs.FingerprintLookup
	if key := os.Getenv("ACOUSTID_APP_KEY"); key != "" {
		client := providers.NewAcoustID(providers.NewClient(&http.Client{}), key)
		identify = func(ctx context.Context, track library.Track) ([]providers.Candidate, error) {
			file, err := library.OpenAudio(roots, track)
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
	handler, err := web.New(web.Config{
		Origin:                os.Getenv("WILLEM_ORIGIN"),
		PasswordHash:          os.Getenv("WILLEM_PASSWORD_HASH"),
		AllowInsecureLoopback: local,
		Library:               index,
		Jobs:                  index,
		Scanner:               jobManager,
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
	if recoverErr := engine.Recover(ctx); recoverErr != nil {
		log.Print("file operation recovery requires attention")
	}
	if _, scanErr := jobManager.StartScan(ctx); scanErr != nil {
		log.Print("could not queue initial library scan")
	}
	if resumeErr := search.Resume(ctx); resumeErr != nil {
		log.Print("could not resume metadata search")
	}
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
	jobManager.Wait()
	search.Wait()
	worker.Wait()
	return err
}
