package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Manifest  ManifestConfig  `json:"manifest"`
	Client    ClientConfig    `json:"client"`
	Selection SelectionConfig `json:"selection"`
}

type ManifestConfig struct {
	Sources        []string `json:"sources"`
	TimeoutSeconds int      `json:"timeout_seconds"`
	Username       string   `json:"username"`
	PasswordFile   string   `json:"password_file"`
}

type ClientConfig struct {
	Type         string `json:"type"`
	RPCURL       string `json:"rpc_url"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	PasswordFile string `json:"password_file"`
}

type SelectionConfig struct {
	Strategy     string   `json:"strategy"`
	MinSeeders   int      `json:"min_seeders"`
	MaxSeeders   int      `json:"max_seeders"`
	Collections  []string `json:"collections"`
	SampleSize   int      `json:"sample_size"`
	MaxAddPerRun int      `json:"max_add_per_run"`
	MaxDiskBytes int64    `json:"max_disk_bytes"`
}

func Load(path string) (Config, error) {
	var c Config
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("parse %s: %w", path, err)
	}
	c.applyDefaults()
	if err := c.validate(); err != nil {
		return c, err
	}
	return c, nil
}

func (c *Config) applyDefaults() {
	if c.Manifest.TimeoutSeconds <= 0 {
		c.Manifest.TimeoutSeconds = 30
	}
	if c.Client.Type == "" {
		c.Client.Type = "transmission"
	}
	if c.Selection.Strategy == "" {
		c.Selection.Strategy = "least-seeded"
	}
	if c.Selection.MinSeeders == 0 {
		c.Selection.MinSeeders = 1
	}
	if c.Selection.MaxAddPerRun <= 0 {
		c.Selection.MaxAddPerRun = 10
	}
}

func (c *Config) validate() error {
	if len(c.Manifest.Sources) == 0 {
		return fmt.Errorf("manifest.sources is empty")
	}
	if c.Client.RPCURL == "" {
		return fmt.Errorf("client.rpc_url is empty")
	}
	if c.Selection.MaxDiskBytes <= 0 {
		return fmt.Errorf("selection.max_disk_bytes must be > 0")
	}
	return nil
}

func (c ClientConfig) ResolvePassword() (string, error) {
	return resolveSecret(c.Password, c.PasswordFile)
}

func (m ManifestConfig) ResolvePassword() (string, error) {
	return resolveSecret("", m.PasswordFile)
}

func resolveSecret(inline, file string) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	}
	return inline, nil
}

func Example() Config {
	return Config{
		Manifest: ManifestConfig{
			Sources:        []string{"http://127.0.0.1:8193/torrents.json"},
			TimeoutSeconds: 30,
			Username:       "",
			PasswordFile:   "",
		},
		Client: ClientConfig{
			Type:         "transmission",
			RPCURL:       "http://127.0.0.1:9091/transmission/rpc",
			Username:     "swarmseed",
			PasswordFile: "/var/lib/swarmseed/rpc-password",
		},
		Selection: SelectionConfig{
			Strategy:     "least-seeded",
			MinSeeders:   1,
			MaxSeeders:   0,
			Collections:  []string{},
			SampleSize:   0,
			MaxAddPerRun: 10,
			MaxDiskBytes: 50 << 30,
		},
	}
}
