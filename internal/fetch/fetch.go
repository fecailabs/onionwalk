package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/fecailabs/onionwalk/internal/socks"
	"github.com/fecailabs/onionwalk/internal/version"
)

const maxBodyBytes = 2 * 1024 * 1024
const maxRedirects = 5

type Client struct {
	ProxyAddr string
	ProxyUser string
	ProxyPass string
	Timeout   time.Duration
}

type Response struct {
	Status   int
	FinalURL string
	Body     string
	Elapsed  time.Duration
}

func (c *Client) Get(ctx context.Context, rawurl string) (*Response, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	dialer := &socks.Dialer{
		ProxyAddr: c.ProxyAddr,
		Username:  c.ProxyUser,
		Password:  c.ProxyPass,
		Timeout:   timeout,
	}
	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		DisableKeepAlives:     true,
		ResponseHeaderTimeout: timeout,
		TLSHandshakeTimeout:   timeout,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errors.New("stopped after 5 redirects")
		}
		return nil
	}
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", rawurl, err)
	}
	req.Header.Set("User-Agent", "onionwalk/"+version.Version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", rawurl, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", rawurl, err)
	}
	return &Response{
		Status:   resp.StatusCode,
		FinalURL: resp.Request.URL.String(),
		Body:     string(body),
		Elapsed:  time.Since(start),
	}, nil
}
