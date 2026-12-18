package proxyroute

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"go-gerbang/types"

	"github.com/gofiber/fiber/v3"
)

var rawClient = &http.Client{ // no Client.Timeout
	Transport: &http.Transport{
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       50 * time.Second,
		ResponseHeaderTimeout: 2 * time.Minute, // starts after the upload finishes
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		DisableCompression:    true,
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type cancelCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b cancelCloser) Close() error { defer b.cancel(); return b.ReadCloser.Close() }

func proxyRaw(c fiber.Ctx, service types.Service) error {
	start := time.Now()
	method, path := c.Method(), c.Path()

	prefix := strings.TrimSuffix(service.Path, "/")
	rest := c.OriginalURL()[len(prefix):] // raw URL: keeps S3 key encoding + query intact
	if rest == "" || rest[0] == '?' {
		rest = "/" + rest
	}

	rq := c.Request()
	var body io.Reader = http.NoBody
	size := int64(0)
	if rq.IsBodyStream() {
		body, size = rq.BodyStream(), int64(rq.Header.ContentLength())
	} else if b := rq.Body(); len(b) > 0 {
		body, size = bytes.NewReader(b), int64(len(b))
	}

	ctx, cancel := context.WithCancel(context.Background())
	fail := func(err error) error {
		cancel()
		return writeProxyErr(c, service, method, path, start, err)
	}

	req, err := http.NewRequestWithContext(ctx, method, service.Url+rest, body)
	if err != nil {
		return fail(err)
	}
	req.ContentLength = size // -1 = chunked

	for h, vs := range c.GetReqHeaders() {
		if isHopHeader(h) || isForwardHeader(h) {
			continue
		}
		for _, v := range vs {
			req.Header.Add(h, v)
		}
	}
	if service.PreserveHost { // SigV4 signs the Host header
		req.Host = string(rq.Header.Host())
	}
	ip := c.IP()
	req.Header.Set("X-Forwarded-For", ip)
	req.Header.Set("X-Forwarded-Proto", c.Scheme())

	resp, err := rawClient.Do(req)
	if err != nil {
		return fail(err)
	}

	copyRespHeaders(c, resp.Header)
	c.Status(resp.StatusCode)
	logV2(c, service, method, path, resp.StatusCode, start, int(resp.ContentLength), nil)

	if method == fiber.MethodHead {
		c.Response().Header.SetContentLength(int(resp.ContentLength))
	}
	if method == fiber.MethodHead || resp.ContentLength == 0 ||
		resp.StatusCode == fiber.StatusNoContent || resp.StatusCode == fiber.StatusNotModified {
		resp.Body.Close()
		cancel()
		return nil
	}

	// fasthttp streams this and closes it when done or when the client disconnects
	c.Response().SetBodyStream(cancelCloser{resp.Body, cancel}, int(resp.ContentLength))
	return nil
}
