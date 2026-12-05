package selector

import (
	"testing"

	"github.com/zrthstr/swarm-seeder/internal/config"
	"github.com/zrthstr/swarm-seeder/internal/manifest"
)

func TestLeastSeededSortsAndFiltersZero(t *testing.T) {
	ts := []manifest.Torrent{
		{InfoHash: "a", SizeBytes: 100, Collection: "comics", Seeders: 5},
		{InfoHash: "b", SizeBytes: 100, Collection: "comics", Seeders: 1},
		{InfoHash: "c", SizeBytes: 100, Collection: "scimag", Seeders: 0},
		{InfoHash: "d", SizeBytes: 100, Collection: "scimag", Seeders: 2},
		{InfoHash: "e", SizeBytes: 100, Collection: "scimag", Seeders: 1},
	}
	s, err := New(config.SelectionConfig{Strategy: "least-seeded", MinSeeders: 1})
	if err != nil {
		t.Fatal(err)
	}
	got := s.Select(ts, State{RemainingBytes: 1000, MaxAdd: 10})
	if len(got) != 4 {
		t.Fatalf("got %d want 4 (zero-seeder excluded)", len(got))
	}
	if got[0].Seeders != 1 {
		t.Fatalf("first should be least-seeded, got seeders=%d", got[0].Seeders)
	}
	if got[len(got)-1].Seeders != 5 {
		t.Fatalf("last should be most-seeded, got seeders=%d", got[len(got)-1].Seeders)
	}
}

func TestBudgetAndHave(t *testing.T) {
	ts := []manifest.Torrent{
		{InfoHash: "a", SizeBytes: 600, Seeders: 1},
		{InfoHash: "b", SizeBytes: 600, Seeders: 1},
		{InfoHash: "c", SizeBytes: 300, Seeders: 1},
	}
	s, _ := New(config.SelectionConfig{MinSeeders: 1})
	got := s.Select(ts, State{Have: map[string]bool{"a": true}, RemainingBytes: 1000, MaxAdd: 10})
	if len(got) != 2 {
		t.Fatalf("got %d want 2 (a owned, b+c fit budget)", len(got))
	}
	var total int64
	for _, x := range got {
		total += x.SizeBytes
	}
	if total > 1000 {
		t.Fatalf("picked %d bytes over budget 1000", total)
	}
}

func TestCollectionsAndMaxAdd(t *testing.T) {
	ts := []manifest.Torrent{
		{InfoHash: "a", SizeBytes: 100, Collection: "scimag", Seeders: 1},
		{InfoHash: "b", SizeBytes: 100, Collection: "comics", Seeders: 1},
		{InfoHash: "c", SizeBytes: 100, Collection: "scimag", Seeders: 1},
	}
	s, _ := New(config.SelectionConfig{MinSeeders: 1, Collections: []string{"scimag"}})
	got := s.Select(ts, State{RemainingBytes: 1000, MaxAdd: 1})
	if len(got) != 1 {
		t.Fatalf("got %d want 1 (max_add cap)", len(got))
	}
	if got[0].Collection != "scimag" {
		t.Fatalf("collection filter failed, got %q", got[0].Collection)
	}
}

func TestUnknownStrategy(t *testing.T) {
	if _, err := New(config.SelectionConfig{Strategy: "nope"}); err == nil {
		t.Fatal("expected error for unknown strategy")
	}
}
