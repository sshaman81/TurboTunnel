package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"turbotunnel/internal/auth"
	"turbotunnel/internal/config"
	"turbotunnel/internal/transport"
	"turbotunnel/internal/tui"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "tt error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage(os.Stdout)
		return nil
	}

	switch args[0] {
	case "tunnel":
		return runTunnel(args[1:])
	case "token":
		return runToken(args[1:])
	case "version":
		fmt.Fprintln(os.Stdout, "tt version 0.1.0")
		return nil
	case "help", "--help", "-h":
		printUsage(os.Stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runTunnel(args []string) error {
	cfg, err := config.LoadCLIConfig(args)
	if err != nil {
		return err
	}

	serverAddr := normalizeQUICAddr(cfg.ServerAddr)
	client := transport.NewClient(serverAddr, cfg.Port)
	if cfg.Route != "" {
		client.SetDesiredRoute(cfg.Route)
	}
	if cfg.Token != "" {
		client.SetToken(cfg.Token)
	}
	if os.Getenv("TT_DISABLE_QUIC") == "1" {
		client.DisableQUIC()
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	session, err := client.Serve(ctx)
	if err != nil {
		return err
	}

	if cfg.Quiet {
		fmt.Fprintln(os.Stdout, session.PublicURL)
		<-ctx.Done()
		return nil
	}

	view := tui.NewStatusView(os.Stdout)
	if err := view.RenderConnected(session, cfg.Port, cfg.ServerAddr); err != nil {
		return err
	}

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	startedAt := time.Now()

	for {
		select {
		case <-ctx.Done():
			return view.RenderShutdown()
		case <-ticker.C:
			if err := view.RenderHeartbeat(session, time.Since(startedAt)); err != nil {
				return err
			}
		}
	}
}

func printUsage(out io.Writer) {
	fmt.Fprintln(out, "TurboTunnel CLI")
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  tt tunnel [--port <port>] [--server-addr <url>] [--route <name>] [--token <token>] [--quiet] [--config <path>]")
	fmt.Fprintln(out, "  tt token create [--redis-addr <addr>] [--account <id>] [--label <name>]")
	fmt.Fprintln(out, "  tt version")
	fmt.Fprintln(out, "  tt help")
}

func normalizeQUICAddr(serverAddr string) string {
	addr := strings.TrimSpace(serverAddr)
	addr = strings.TrimPrefix(addr, "https://")
	addr = strings.TrimPrefix(addr, "http://")

	if !strings.Contains(addr, ":") {
		addr += ":8080"
	}

	return addr
}

func runToken(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing token subcommand")
	}

	switch args[0] {
	case "create":
		return runTokenCreate(args[1:])
	default:
		return fmt.Errorf("unknown token subcommand %q", args[0])
	}
}

func runTokenCreate(args []string) error {
	redisAddr := "127.0.0.1:6379"
	accountID := "local-dev"
	label := "default"

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--redis-addr" && i+1 < len(args):
			redisAddr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--redis-addr="):
			redisAddr = strings.TrimPrefix(arg, "--redis-addr=")
		case arg == "--account" && i+1 < len(args):
			accountID = args[i+1]
			i++
		case strings.HasPrefix(arg, "--account="):
			accountID = strings.TrimPrefix(arg, "--account=")
		case arg == "--label" && i+1 < len(args):
			label = args[i+1]
			i++
		case strings.HasPrefix(arg, "--label="):
			label = strings.TrimPrefix(arg, "--label=")
		}
	}

	store := auth.NewStore(redisAddr)
	record, err := store.CreateToken(context.Background(), accountID, label)
	if err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, record.Token)
	return nil
}
