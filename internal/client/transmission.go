package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type transmission struct {
	url    string
	user   string
	pass   string
	sid    string
	client *http.Client
}

func newTransmission(url, user, pass string) *transmission {
	return &transmission{
		url:    url,
		user:   user,
		pass:   pass,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

type rpcRequest struct {
	Method    string `json:"method"`
	Arguments any    `json:"arguments,omitempty"`
}

type rpcResponse struct {
	Result    string          `json:"result"`
	Arguments json.RawMessage `json:"arguments"`
}

func (t *transmission) call(ctx context.Context, method string, args any) (json.RawMessage, error) {
	body, err := json.Marshal(rpcRequest{Method: method, Arguments: args})
	if err != nil {
		return nil, err
	}
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		if t.sid != "" {
			req.Header.Set("X-Transmission-Session-Id", t.sid)
		}
		if t.user != "" {
			req.SetBasicAuth(t.user, t.pass)
		}
		resp, err := t.client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusConflict {
			t.sid = resp.Header.Get("X-Transmission-Session-Id")
			resp.Body.Close()
			continue
		}
		data, readErr := readAllClose(resp)
		if readErr != nil {
			return nil, readErr
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("transmission %s: status %d", method, resp.StatusCode)
		}
		var r rpcResponse
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, err
		}
		if r.Result != "success" {
			return nil, fmt.Errorf("transmission %s: %s", method, r.Result)
		}
		return r.Arguments, nil
	}
	return nil, fmt.Errorf("transmission %s: session-id handshake failed", method)
}

func (t *transmission) Current(ctx context.Context) ([]Torrent, error) {
	raw, err := t.call(ctx, "torrent-get", map[string]any{
		"fields": []string{"hashString", "sizeWhenDone"},
	})
	if err != nil {
		return nil, err
	}
	var out struct {
		Torrents []struct {
			HashString   string `json:"hashString"`
			SizeWhenDone int64  `json:"sizeWhenDone"`
		} `json:"torrents"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	ts := make([]Torrent, 0, len(out.Torrents))
	for _, x := range out.Torrents {
		ts = append(ts, Torrent{InfoHash: x.HashString, SizeBytes: x.SizeWhenDone})
	}
	return ts, nil
}

func (t *transmission) Add(ctx context.Context, magnet, name string) error {
	_, err := t.call(ctx, "torrent-add", map[string]any{
		"filename": magnet,
	})
	return err
}

func readAllClose(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
