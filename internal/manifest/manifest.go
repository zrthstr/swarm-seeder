package manifest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Torrent struct {
	InfoHash   string   `json:"infohash"`
	Name       string   `json:"name"`
	SizeBytes  int64    `json:"size_bytes"`
	Collection string   `json:"collection"`
	Trackers   []string `json:"trackers"`
	Seeders    int      `json:"seeders"`
	Leechers   int      `json:"leechers"`
}

func LoadFirst(ctx context.Context, sources []string, timeout time.Duration, user, pass string) ([]Torrent, error) {
	var last error
	for _, s := range sources {
		ts, err := Load(ctx, s, timeout, user, pass)
		if err == nil {
			return ts, nil
		}
		last = err
	}
	if last == nil {
		last = fmt.Errorf("no manifest sources configured")
	}
	return nil, last
}

func Load(ctx context.Context, source string, timeout time.Duration, user, pass string) ([]Torrent, error) {
	var (
		data []byte
		err  error
	)
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		data, err = fetchHTTP(ctx, source, timeout, user, pass)
	} else {
		data, err = os.ReadFile(strings.TrimPrefix(source, "file://"))
	}
	if err != nil {
		return nil, err
	}
	var ts []Torrent
	if err := json.Unmarshal(data, &ts); err != nil {
		return nil, fmt.Errorf("parse manifest %s: %w", source, err)
	}
	return ts, nil
}

func fetchHTTP(ctx context.Context, url string, timeout time.Duration, user, pass string) ([]byte, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if user != "" {
		req.SetBasicAuth(user, pass)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest %s: status %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}
