package selector

import (
	"fmt"
	"sort"

	"github.com/zrthstr/swarm-seeder/internal/config"
	"github.com/zrthstr/swarm-seeder/internal/manifest"
)

type State struct {
	Have           map[string]bool
	RemainingBytes int64
	MaxAdd         int
}

type Strategy interface {
	Select(torrents []manifest.Torrent, st State) []manifest.Torrent
}

func New(cfg config.SelectionConfig) (Strategy, error) {
	switch cfg.Strategy {
	case "", "least-seeded":
		return leastSeeded{
			minSeeders:  cfg.MinSeeders,
			maxSeeders:  cfg.MaxSeeders,
			collections: toSet(cfg.Collections),
		}, nil
	default:
		return nil, fmt.Errorf("unknown selection strategy %q", cfg.Strategy)
	}
}

type leastSeeded struct {
	minSeeders  int
	maxSeeders  int
	collections map[string]bool
}

func (s leastSeeded) Select(torrents []manifest.Torrent, st State) []manifest.Torrent {
	var eligible []manifest.Torrent
	for _, t := range torrents {
		if t.InfoHash == "" || t.SizeBytes <= 0 {
			continue
		}
		if st.Have != nil && st.Have[t.InfoHash] {
			continue
		}
		if t.Seeders < s.minSeeders {
			continue
		}
		if s.maxSeeders > 0 && t.Seeders > s.maxSeeders {
			continue
		}
		if len(s.collections) > 0 && !s.collections[t.Collection] {
			continue
		}
		eligible = append(eligible, t)
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].Seeders != eligible[j].Seeders {
			return eligible[i].Seeders < eligible[j].Seeders
		}
		return eligible[i].SizeBytes < eligible[j].SizeBytes
	})
	var picked []manifest.Torrent
	remaining := st.RemainingBytes
	for _, t := range eligible {
		if st.MaxAdd > 0 && len(picked) >= st.MaxAdd {
			break
		}
		if t.SizeBytes > remaining {
			continue
		}
		picked = append(picked, t)
		remaining -= t.SizeBytes
	}
	return picked
}

func toSet(xs []string) map[string]bool {
	if len(xs) == 0 {
		return nil
	}
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}
