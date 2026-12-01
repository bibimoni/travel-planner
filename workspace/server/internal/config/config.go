// Package config loads the typed application Config with koanf.
//
// Sources, later ones override earlier ones:
//
//  1. config/api/config.yaml  non-secret settings, committed; mounted by Compose, path set with -config
//  2. .env                  secrets for local development, git-ignored (optional)
//  3. environment variables secrets in deployed environments
//
// Variables use the HARMOTREK_ prefix; "__" separates nesting levels:
// HARMOTREK_DATABASE__URL → database.url.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const envPrefix = "HARMOTREK_"

const EnvDevelopment = "development"

type Config struct {
	Environment string   `koanf:"environment"`
	Log         Log      `koanf:"log"`
	Server      Server   `koanf:"server"`
	Database    Database `koanf:"database"`
	Matrix      Matrix   `koanf:"matrix"`
	CORS        CORS     `koanf:"cors"`
}

type Log struct {
	Level string `koanf:"level"`
}

type Server struct {
	Host            string        `koanf:"host"`
	Port            int           `koanf:"port"`
	ReadTimeout     time.Duration `koanf:"read_timeout"`
	WriteTimeout    time.Duration `koanf:"write_timeout"`
	ShutdownTimeout time.Duration `koanf:"shutdown_timeout"`
}

type Database struct {
	URL string `koanf:"url"` // secret: set HARMOTREK_DATABASE__URL
}

type Matrix struct {
	ServerName string `koanf:"server_name"`
}

type CORS struct {
	AllowedOrigins []string `koanf:"allowed_origins"`
}

func (c Config) Addr() string        { return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port) }
func (c Config) IsDevelopment() bool { return c.Environment == EnvDevelopment }

// Load reads configPath (YAML), then envPath (.env, optional), then the process environment.
func Load(configPath, envPath string) (Config, error) {
	k := koanf.New(".")

	if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
		return Config{}, fmt.Errorf("load %s: %w", configPath, err)
	}

	if _, err := os.Stat(envPath); err == nil {
		if err := k.Load(file.Provider(envPath), dotenv.ParserEnvWithValue(envPrefix, ".", envKey)); err != nil {
			return Config{}, fmt.Errorf("load %s: %w", envPath, err)
		}
	}

	if err := k.Load(env.Provider(".", env.Opt{Prefix: envPrefix, TransformFunc: func(key, value string) (string, any) {
		return envKey(key, value)
	}}), nil); err != nil {
		return Config{}, fmt.Errorf("load environment: %w", err)
	}

	var cfg Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{Tag: "koanf"}); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	return cfg, cfg.validate()
}

var listKeys = map[string]bool{"cors.allowed_origins": true}

// envKey maps HARMOTREK_DATABASE__URL → database.url.
func envKey(key, value string) (string, any) {
	key = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(key, envPrefix)), "__", ".")
	if listKeys[key] {
		return key, strings.Split(value, ",")
	}
	return key, value
}

func (c Config) validate() error {
	var errs []error
	if c.Database.URL == "" {
		errs = append(errs, errors.New("database.url is empty: set HARMOTREK_DATABASE__URL in .env or the environment"))
	}
	if !c.IsDevelopment() && len(c.CORS.AllowedOrigins) == 0 {
		errs = append(errs, errors.New("cors.allowed_origins is empty: list the web app origins (every origin is allowed only in development)"))
	}
	if c.Server.Port <= 0 {
		errs = append(errs, errors.New("server.port must be positive"))
	}
	return errors.Join(errs...)
}
