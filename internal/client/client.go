package client

import (
	"context"
	"fmt"

	"github.com/zrthstr/swarm-seeder/internal/config"
)

type Torrent struct {
	InfoHash  string
	SizeBytes int64
}

type Client interface {
	Current(ctx context.Context) ([]Torrent, error)
	Add(ctx context.Context, magnet, name string) error
}

func New(cfg config.ClientConfig) (Client, error) {
	switch cfg.Type {
	case "", "transmission":
		pw, err := cfg.ResolvePassword()
		if err != nil {
			return nil, fmt.Errorf("resolve client password: %w", err)
		}
		return newTransmission(cfg.RPCURL, cfg.Username, pw), nil
	default:
		return nil, fmt.Errorf("unknown client type %q", cfg.Type)
	}
}
