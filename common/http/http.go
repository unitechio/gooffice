package http

import (
	"bytes"
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"time"
)

// setting http request setting
type setting struct {
	headers map[string]string
	cookies []*http.Cookie
	close   bool
}

// Option configures how we set up the http request.
type Option func(s *setting)

// WithHeader specifies the header to http request.
func WithHeader(key, value string) Option {
	return func(s *setting) {
		s.headers[key] = value
	}
}

// WithCookies specifies the cookies to http request.
func WithCookies(cookies ...*http.Cookie) Option {
	return func(s *setting) {
		s.cookies = cookies
	}
}

// WithClose specifies close the connection after
// replying to this request (for servers) or after sending this
// request and reading its response (for clients).
func WithClose() Option {
	return func(s *setting) {
		s.close = true
	}
}

// Client is the interface for a http client.
type Client interface {
	// Do sends an  request and returns an  response.
	// Should use context to specify the timeout for request.
	Do(ctx context.Context, method, reqURL string, body []byte, options ...Option) (*http.Response, error)
}

type hclient struct {
	client *http.Client
}

func (c *hclient) Do(ctx context.Context, method, reqURL string, body []byte, options ...Option) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, reqURL, bytes.NewBuffer(body))

	if err != nil {
		return nil, err
	}

	setting := new(setting)

	if len(options) != 0 {
		setting.headers = make(map[string]string)

		for _, f := range options {
			f(setting)
		}
	}

	// headers
	if len(setting.headers) != 0 {
		for k, v := range setting.headers {
			req.Header.Set(k, v)
		}
	}

	// cookies
	if len(setting.cookies) != 0 {
		for _, v := range setting.cookies {
			req.AddCookie(v)
		}
	}

	if setting.close {
		req.Close = true
	}

	resp, err := c.client.Do(req)

	if err != nil {
		// If the context has been canceled, the context's error is probably more useful.
		select {
		case <-ctx.Done():
			err = ctx.Err()
		default:
		}

		return nil, err
	}

	return resp, err
}

// NewClient returns a new http client
func NewClient(client *http.Client) Client {
	return &hclient{
		client: client,
	}
}

// defaultClient default http client
var defaultClient = NewClient(&http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 60 * time.Second,
		}).DialContext,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		MaxIdleConns:          0,
		MaxIdleConnsPerHost:   1000,
		MaxConnsPerHost:       1000,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	},
})

// Get issues a GET to the specified URL.
func Get(ctx context.Context, reqURL string, options ...Option) (*http.Response, error) {
	return defaultClient.Do(ctx, http.MethodGet, reqURL, nil, options...)
}

// Post issues a POST to the specified URL.
func Post(ctx context.Context, reqURL string, body []byte, options ...Option) (*http.Response, error) {
	return defaultClient.Do(ctx, http.MethodPost, reqURL, body, options...)
}

// PostForm issues a POST to the specified URL, with data's keys and values URL-encoded as the request body.
func PostForm(ctx context.Context, reqURL string, data url.Values, options ...Option) (*http.Response, error) {
	options = append(options, WithHeader("Content-Type", "application/x-www-form-urlencoded"))

	return defaultClient.Do(ctx, http.MethodPost, reqURL, []byte(data.Encode()), options...)
}

// Do sends an  request and returns an  response
func Do(ctx context.Context, method, reqURL string, body []byte, options ...Option) (*http.Response, error) {
	return defaultClient.Do(ctx, method, reqURL, body, options...)
}
