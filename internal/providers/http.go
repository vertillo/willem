package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxResponseSize = 4 * 1024 * 1024

type Client struct {
	http     *http.Client
	mu       sync.Mutex
	next     time.Time
	interval time.Duration
	slots    chan struct{}
}

func NewClient(transport *http.Client) *Client {
	return &Client{http: transport, slots: make(chan struct{}, 1)}
}

type HTTPError struct{ Status int }

func (e HTTPError) Error() string { return fmt.Sprintf("metadata endpoint returned HTTP %d", e.Status) }

func (c *Client) JSON(ctx context.Context, method, endpoint string, form url.Values, headers http.Header, destination any) error {
	ctx, cancel := context.WithTimeout(ctx, 24*time.Second)
	defer cancel()
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	for attempt := 0; attempt < 3; attempt++ {
		c.mu.Lock()
		wait := time.Until(c.next)
		c.mu.Unlock()
		if err := waitFor(ctx, wait); err != nil {
			return err
		}
		var body io.Reader
		if form != nil {
			body = strings.NewReader(form.Encode())
		}
		req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
		if err != nil {
			return ErrUnavailable
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "willem/0.1 (personal metadata manager)")
		for key, values := range headers {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		c.mu.Lock()
		c.next = time.Now().Add(c.interval)
		c.mu.Unlock()
		response, err := c.http.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return ErrUnavailable
		}
		if response.StatusCode == http.StatusOK {
			reader := io.LimitReader(response.Body, maxResponseSize+1)
			payload, err := io.ReadAll(reader)
			response.Body.Close()
			if err != nil || len(payload) > maxResponseSize {
				return ErrUnavailable
			}
			if err = json.Unmarshal(payload, destination); err != nil {
				return ErrUnavailable
			}
			return nil
		}
		status := HTTPError{response.StatusCode}
		retryAfter := response.Header.Get("Retry-After")
		response.Body.Close()
		if (status.Status != 429 && status.Status != 503) || attempt == 2 {
			return status
		}
		delay := retryDelay(retryAfter, attempt)
		c.mu.Lock()
		if deadline := time.Now().Add(delay); deadline.After(c.next) {
			c.next = deadline
		}
		c.mu.Unlock()
		if delay > 5*time.Second {
			return status
		}
	}
	return ErrUnavailable
}

func retryDelay(value string, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 && seconds <= 86400 {
		return time.Duration(seconds) * time.Second
	}
	if until, err := http.ParseTime(value); err == nil {
		return max(0, time.Until(until))
	}
	return time.Duration(attempt+1) * time.Second
}

func waitFor(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func endpoint(base, path string, params url.Values) string {
	return base + path + "?" + params.Encode()
}

func emptyID(id string) error {
	if id == "" {
		return errors.New("missing metadata release ID")
	}
	return nil
}
