package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/betulaydurmuss/seamline/internal/logging"
	"github.com/betulaydurmuss/seamline/internal/server"
)

func init() {
	register(command{"serve", "decide conflicts in the browser", serveCmd})
}

func serveCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("serve", stderr, "[FILE | OURS BASE THEIRS]")
	repository := fs.String("repo", "", "work on the conflicts of this git repository")
	out := fs.String("out", "", "where the result of three files is saved")
	algorithm := fs.algorithm()
	addr := fs.String("addr", "127.0.0.1:8777", "panel listen address")
	listenAny := fs.Bool("listen-any", false, "permit a panel address other than loopback")
	token := fs.String("token", os.Getenv("SEAMLINE_TOKEN"), "API token (default $SEAMLINE_TOKEN)")
	logFormat := fs.String("log-format", "text", "log format: text or json")
	logLevel := fs.String("log-level", "info", "log level")
	if err := fs.read(args); err != nil {
		return err
	}
	if err := checkListen(*addr, *listenAny); err != nil {
		return err
	}
	work, err := openSession(fs.args, *repository, *out, *algorithm)
	if err != nil {
		return err
	}
	if *listenAny && *token == "" {
		return errors.New("-listen-any needs -token (or $SEAMLINE_TOKEN): anybody could decide and save")
	}
	log, err := logging.New(stderr, *logFormat, *logLevel)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Handler: server.New(server.Options{
			Log: log, Session: work, Token: *token, Version: version,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	link := panelURL(ln.Addr().String(), *token)
	log.Info("panel", "url", link)
	fmt.Fprintf(stdout, "panel: %s\n", link)
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err = <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// checkListen refuses an address outside loopback unless allowed.
func checkListen(addr string, anyAddr bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("listen address %q: %w", addr, err)
	}
	if anyAddr || strings.EqualFold(host, "localhost") {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("refusing to listen on %q: use a loopback address or pass -listen-any", addr)
}

func panelURL(addr, token string) string {
	u := url.URL{Scheme: "http", Host: addr, Path: "/"}
	if token != "" {
		u.RawQuery = url.Values{"token": {token}}.Encode()
	}
	return u.String()
}
