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
	"willem/internal/library"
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
	handler, err := web.New(web.Config{
		Origin:                os.Getenv("WILLEM_ORIGIN"),
		PasswordHash:          os.Getenv("WILLEM_PASSWORD_HASH"),
		AllowInsecureLoopback: local,
		Library:               index,
	})
	if err != nil {
		return err
	}
	server := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	scanDone := make(chan struct{})
	go func() {
		defer close(scanDone)
		if err := library.Scan(ctx, roots, index, audio.Probe); err != nil && ctx.Err() == nil {
			log.Print("initial library scan failed")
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
	<-scanDone
	return err
}
