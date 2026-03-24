package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"turbotunnel/internal/config"
	"turbotunnel/internal/db"
	"turbotunnel/internal/transport"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "ttd error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage(os.Stdout)
		return nil
	}

	switch args[0] {
	case "serve":
		return runServe(args[1:])
	case "migrate":
		return runMigrate(args[1:])
	case "version":
		fmt.Fprintln(os.Stdout, "ttd version 0.1.0")
		return nil
	case "help", "--help", "-h":
		printUsage(os.Stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runServe(args []string) error {
	cfg, err := config.LoadServerConfig(args)
	if err != nil {
		return err
	}

	server, err := transport.NewServer(cfg.ListenAddr, cfg.PublicAddr, cfg.PublicTLSAddr, cfg.RedisAddr)
	if err != nil {
		return err
	}

	fmt.Fprintf(
		os.Stdout,
		"ttd server starting on tunnel=%s public-http=%s public-https=%s with redis=%s\n",
		cfg.ListenAddr,
		cfg.PublicAddr,
		cfg.PublicTLSAddr,
		cfg.RedisAddr,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return server.ListenAndServe(ctx)
}

func printUsage(out io.Writer) {
	fmt.Fprintln(out, "TurboTunnel Server")
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  ttd serve [--listen-addr <addr>] [--public-addr <addr>] [--public-tls-addr <addr>] [--redis-addr <addr>] [--database-dsn <dsn>] [--config <path>]")
	fmt.Fprintln(out, "  ttd migrate [--database-dsn <dsn>] [--config <path>]")
	fmt.Fprintln(out, "  ttd version")
	fmt.Fprintln(out, "  ttd help")
}

func runMigrate(args []string) error {
	cfg, err := config.LoadServerConfig(args)
	if err != nil {
		return err
	}

	if err := db.RunMigrations(context.Background(), cfg.DatabaseDSN); err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, "database migrations applied")
	return nil
}
