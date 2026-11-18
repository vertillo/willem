package main

import (
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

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
	handler, err := web.New(web.Config{
		Origin:                os.Getenv("WILLEM_ORIGIN"),
		PasswordHash:          os.Getenv("WILLEM_PASSWORD_HASH"),
		AllowInsecureLoopback: local,
	})
	if err != nil {
		return err
	}
	server := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	return server.ListenAndServe()
}
