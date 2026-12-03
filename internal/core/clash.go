package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/coder/websocket"
)

// Clash is a minimal client for the sing-box Clash API.
type Clash struct {
	base   string
	secret string
	http   *http.Client
}

func NewClash(port int, secret string) *Clash {
	return &Clash{
		base:   fmt.Sprintf("http://127.0.0.1:%d", port),
		secret: secret,
		http:   &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Clash) do(ctx context.Context, method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("clash api %s: %s %s", path, resp.Status, string(msg))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Ready reports whether the core API is answering.
func (c *Clash) Ready(ctx context.Context) bool {
	var v map[string]any
	return c.do(ctx, http.MethodGet, "/version", nil, &v) == nil
}

// Version returns the sing-box version reported by the API.
func (c *Clash) Version(ctx context.Context) (string, error) {
	var v struct {
		Version string `json:"version"`
	}
	err := c.do(ctx, http.MethodGet, "/version", nil, &v)
	return v.Version, err
}

// Select switches the active outbound inside a selector group.
func (c *Clash) Select(ctx context.Context, group, tag string) error {
	return c.do(ctx, http.MethodPut, "/proxies/"+url.PathEscape(group), map[string]string{"name": tag}, nil)
}

// Delay measures latency for a single outbound.
func (c *Clash) Delay(ctx context.Context, tag, testURL string, timeoutMS int) (int, error) {
	q := url.Values{}
	q.Set("url", testURL)
	q.Set("timeout", strconv.Itoa(timeoutMS))
	var v struct {
		Delay int `json:"delay"`
	}
	err := c.do(ctx, http.MethodGet, "/proxies/"+url.PathEscape(tag)+"/delay?"+q.Encode(), nil, &v)
	return v.Delay, err
}

// Traffic streams traffic samples until ctx is cancelled.
func (c *Clash) Traffic(ctx context.Context) (<-chan Traffic, error) {
	conn, err := c.dial(ctx, "/traffic")
	if err != nil {
		return nil, err
	}
	ch := make(chan Traffic, 8)
	go func() {
		defer close(ch)
		defer conn.Close(websocket.StatusNormalClosure, "")
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var t Traffic
			if json.Unmarshal(data, &t) == nil {
				select {
				case ch <- t:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return ch, nil
}

// Logs streams core logs from the Clash API.
func (c *Clash) Logs(ctx context.Context, level string) (<-chan LogEntry, error) {
	conn, err := c.dial(ctx, "/logs?level="+url.QueryEscape(level))
	if err != nil {
		return nil, err
	}
	ch := make(chan LogEntry, 64)
	go func() {
		defer close(ch)
		defer conn.Close(websocket.StatusNormalClosure, "")
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var raw struct {
				Type    string `json:"type"`
				Payload string `json:"payload"`
			}
			if json.Unmarshal(data, &raw) != nil {
				continue
			}
			select {
			case ch <- LogEntry{Level: raw.Type, Message: raw.Payload, Time: time.Now().UnixMilli()}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}

func (c *Clash) dial(ctx context.Context, path string) (*websocket.Conn, error) {
	u := "ws://" + c.base[len("http://"):] + path
	if c.secret != "" {
		sep := "?"
		if len(path) > 0 && bytes.ContainsRune([]byte(path), '?') {
			sep = "&"
		}
		u += sep + "token=" + url.QueryEscape(c.secret)
	}
	dctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(dctx, u, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": []string{"Bearer " + c.secret}},
	})
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(1 << 20)
	return conn, nil
}

// WaitReady polls the API until it responds or the timeout expires.
func (c *Clash) WaitReady(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.Ready(ctx) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(120 * time.Millisecond):
		}
	}
	return fmt.Errorf("ядро не ответило за %s", timeout)
}

// PortFree reports whether a TCP port on loopback can be bound.
func PortFree(port int) bool {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = l.Close()
	return true
}
