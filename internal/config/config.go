package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CLIConfig struct {
	Port       int    `json:"port"`
	ServerAddr string `json:"server_addr"`
	Route      string `json:"route"`
	Token      string `json:"token"`
	Quiet      bool   `json:"quiet"`
	ConfigPath string `json:"-"`
}

type ServerConfig struct {
	ListenAddr string `json:"listen_addr"`
	PublicAddr string `json:"public_addr"`
	PublicTLSAddr string `json:"public_tls_addr"`
	RedisAddr  string `json:"redis_addr"`
	DatabaseDSN string `json:"database_dsn"`
	ConfigPath string `json:"-"`
}

func DefaultCLIConfig() CLIConfig {
	return CLIConfig{
		Port:       3000,
		ServerAddr: "https://turbotunnel.local",
		Route:      "",
		Token:      "",
		Quiet:      false,
	}
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		ListenAddr: ":8080",
		PublicAddr: ":9080",
		PublicTLSAddr: ":9443",
		RedisAddr:  "127.0.0.1:6379",
		DatabaseDSN: "postgres://localhost:5432/turbotunnel?sslmode=disable",
	}
}

func LoadCLIConfig(args []string) (CLIConfig, error) {
	cfg := DefaultCLIConfig()
	cfg.ConfigPath = findConfigPath(args)

	if err := mergeCLIFileConfig(&cfg); err != nil {
		return CLIConfig{}, err
	}

	applyCLIEnv(&cfg)
	applyCLIArgs(&cfg, args)

	if err := cfg.Validate(); err != nil {
		return CLIConfig{}, err
	}

	return cfg, nil
}

func LoadServerConfig(args []string) (ServerConfig, error) {
	cfg := DefaultServerConfig()
	cfg.ConfigPath = findConfigPath(args)

	if err := mergeServerFileConfig(&cfg); err != nil {
		return ServerConfig{}, err
	}

	applyServerEnv(&cfg)
	applyServerArgs(&cfg, args)

	if err := cfg.Validate(); err != nil {
		return ServerConfig{}, err
	}

	return cfg, nil
}

func (c CLIConfig) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid port %d: must be between 1 and 65535", c.Port)
	}
	if strings.TrimSpace(c.ServerAddr) == "" {
		return errors.New("server address is required")
	}
	if c.Route != "" && !isValidRouteName(c.Route) {
		return errors.New("route must use lowercase letters, numbers, or hyphens")
	}
	return nil
}

func (c ServerConfig) Validate() error {
	if strings.TrimSpace(c.ListenAddr) == "" {
		return errors.New("listen address is required")
	}
	if strings.TrimSpace(c.RedisAddr) == "" {
		return errors.New("redis address is required")
	}
	if strings.TrimSpace(c.PublicAddr) == "" {
		return errors.New("public address is required")
	}
	if strings.TrimSpace(c.PublicTLSAddr) == "" {
		return errors.New("public TLS address is required")
	}
	if strings.TrimSpace(c.DatabaseDSN) == "" {
		return errors.New("database DSN is required")
	}
	return nil
}

func mergeCLIFileConfig(cfg *CLIConfig) error {
	if strings.TrimSpace(cfg.ConfigPath) == "" {
		return nil
	}

	var fileCfg CLIConfig
	if err := loadJSONConfig(cfg.ConfigPath, &fileCfg); err != nil {
		return err
	}

	if fileCfg.Port != 0 {
		cfg.Port = fileCfg.Port
	}
	if strings.TrimSpace(fileCfg.ServerAddr) != "" {
		cfg.ServerAddr = fileCfg.ServerAddr
	}
	if strings.TrimSpace(fileCfg.Route) != "" {
		cfg.Route = fileCfg.Route
	}
	if strings.TrimSpace(fileCfg.Token) != "" {
		cfg.Token = fileCfg.Token
	}
	cfg.Quiet = fileCfg.Quiet

	return nil
}

func mergeServerFileConfig(cfg *ServerConfig) error {
	if strings.TrimSpace(cfg.ConfigPath) == "" {
		return nil
	}

	var fileCfg ServerConfig
	if err := loadJSONConfig(cfg.ConfigPath, &fileCfg); err != nil {
		return err
	}

	if strings.TrimSpace(fileCfg.ListenAddr) != "" {
		cfg.ListenAddr = fileCfg.ListenAddr
	}
	if strings.TrimSpace(fileCfg.PublicAddr) != "" {
		cfg.PublicAddr = fileCfg.PublicAddr
	}
	if strings.TrimSpace(fileCfg.PublicTLSAddr) != "" {
		cfg.PublicTLSAddr = fileCfg.PublicTLSAddr
	}
	if strings.TrimSpace(fileCfg.RedisAddr) != "" {
		cfg.RedisAddr = fileCfg.RedisAddr
	}
	if strings.TrimSpace(fileCfg.DatabaseDSN) != "" {
		cfg.DatabaseDSN = fileCfg.DatabaseDSN
	}

	return nil
}

func applyCLIEnv(cfg *CLIConfig) {
	if value, ok := os.LookupEnv("TT_PORT"); ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.Port = parsed
		}
	}
	if value, ok := os.LookupEnv("TT_SERVER_ADDR"); ok && strings.TrimSpace(value) != "" {
		cfg.ServerAddr = value
	}
	if value, ok := os.LookupEnv("TT_ROUTE"); ok && strings.TrimSpace(value) != "" {
		cfg.Route = value
	}
	if value, ok := os.LookupEnv("TT_TOKEN"); ok && strings.TrimSpace(value) != "" {
		cfg.Token = value
	}
	if value, ok := os.LookupEnv("TT_QUIET"); ok {
		cfg.Quiet = parseBool(value)
	}
}

func applyServerEnv(cfg *ServerConfig) {
	if value, ok := os.LookupEnv("TT_LISTEN_ADDR"); ok && strings.TrimSpace(value) != "" {
		cfg.ListenAddr = value
	}
	if value, ok := os.LookupEnv("TT_REDIS_ADDR"); ok && strings.TrimSpace(value) != "" {
		cfg.RedisAddr = value
	}
	if value, ok := os.LookupEnv("TT_PUBLIC_ADDR"); ok && strings.TrimSpace(value) != "" {
		cfg.PublicAddr = value
	}
	if value, ok := os.LookupEnv("TT_PUBLIC_TLS_ADDR"); ok && strings.TrimSpace(value) != "" {
		cfg.PublicTLSAddr = value
	}
	if value, ok := os.LookupEnv("TT_DATABASE_DSN"); ok && strings.TrimSpace(value) != "" {
		cfg.DatabaseDSN = value
	}
}

func loadJSONConfig(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config %q: %w", path, err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("parse config %q: %w", path, err)
	}

	return nil
}

func parseBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func findConfigPath(args []string) string {
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--config" && i+1 < len(args) {
			return args[i+1]
		}

		if strings.HasPrefix(arg, "--config=") {
			return strings.TrimPrefix(arg, "--config=")
		}
	}

	return ""
}

func applyCLIArgs(cfg *CLIConfig, args []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]

		switch {
		case arg == "--port" && i+1 < len(args):
			if parsed, err := strconv.Atoi(args[i+1]); err == nil {
				cfg.Port = parsed
			}
			i++
		case strings.HasPrefix(arg, "--port="):
			if parsed, err := strconv.Atoi(strings.TrimPrefix(arg, "--port=")); err == nil {
				cfg.Port = parsed
			}
		case arg == "--server-addr" && i+1 < len(args):
			cfg.ServerAddr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--server-addr="):
			cfg.ServerAddr = strings.TrimPrefix(arg, "--server-addr=")
		case arg == "--route" && i+1 < len(args):
			cfg.Route = args[i+1]
			i++
		case strings.HasPrefix(arg, "--route="):
			cfg.Route = strings.TrimPrefix(arg, "--route=")
		case arg == "--token" && i+1 < len(args):
			cfg.Token = args[i+1]
			i++
		case strings.HasPrefix(arg, "--token="):
			cfg.Token = strings.TrimPrefix(arg, "--token=")
		case arg == "--quiet":
			cfg.Quiet = true
		case arg == "--no-quiet":
			cfg.Quiet = false
		}
	}
}

func isValidRouteName(value string) bool {
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			continue
		}
		return false
	}
	return value != ""
}

func applyServerArgs(cfg *ServerConfig, args []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]

		switch {
		case arg == "--listen-addr" && i+1 < len(args):
			cfg.ListenAddr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--listen-addr="):
			cfg.ListenAddr = strings.TrimPrefix(arg, "--listen-addr=")
		case arg == "--redis-addr" && i+1 < len(args):
			cfg.RedisAddr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--redis-addr="):
			cfg.RedisAddr = strings.TrimPrefix(arg, "--redis-addr=")
		case arg == "--public-addr" && i+1 < len(args):
			cfg.PublicAddr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--public-addr="):
			cfg.PublicAddr = strings.TrimPrefix(arg, "--public-addr=")
		case arg == "--public-tls-addr" && i+1 < len(args):
			cfg.PublicTLSAddr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--public-tls-addr="):
			cfg.PublicTLSAddr = strings.TrimPrefix(arg, "--public-tls-addr=")
		case arg == "--database-dsn" && i+1 < len(args):
			cfg.DatabaseDSN = args[i+1]
			i++
		case strings.HasPrefix(arg, "--database-dsn="):
			cfg.DatabaseDSN = strings.TrimPrefix(arg, "--database-dsn=")
		}
	}
}
