package proxyroute

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"go-gerbang/handlers"
	"go-gerbang/models"
	"go-gerbang/types"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

const (
	maxBuffered  = 2 << 20
	proxyTimeout = 30 * time.Second
	logSnippet   = 512
)

var v2Client = &http.Client{ // no Client.Timeout
	Transport: &http.Transport{
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   50,
		MaxConnsPerHost:       250,
		IdleConnTimeout:       50 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		DisableCompression:    true,
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

var hopHeaders = map[string]struct{}{
	"Connection": {}, "Keep-Alive": {}, "Proxy-Authenticate": {},
	"Proxy-Authorization": {}, "Te": {}, "Trailer": {},
	"Transfer-Encoding": {}, "Upgrade": {},
}

func isHopHeader(h string) bool {
	_, ok := hopHeaders[http.CanonicalHeaderKey(h)]
	return ok
}

func isForwardHeader(h string) bool {
	h = strings.ToLower(h)
	return strings.HasPrefix(h, "x-forwarded-") || h == "x-real-ip" || h == "forwarded"
}

func copyRespHeaders(c fiber.Ctx, h http.Header) {
	for k, vs := range h {
		lk := strings.ToLower(k)
		if isHopHeader(k) || lk == "content-length" || strings.HasPrefix(lk, "access-control-") {
			continue // gateway owns CORS
		}
		if lk == "set-cookie" {
			for _, v := range vs {
				c.Append(k, v)
			}
			continue
		}
		c.Set(k, strings.Join(vs, ", "))
	}
}

func proxyV2(c fiber.Ctx, service types.Service) error {
	start := time.Now()
	method, path := c.Method(), c.Path() // Path() has no query string, safe to log

	prefix := strings.TrimSuffix(service.Path, "/")
	rest := c.OriginalURL()[len(prefix):]
	if rest == "" || rest[0] == '?' {
		rest = "/" + rest
	}

	ctx, cancel := context.WithCancel(context.Background())
	timer := time.AfterFunc(proxyTimeout, cancel) // covers connect + headers + small bodies
	fail := func(err error) error {
		timer.Stop()
		cancel()
		return writeProxyErr(c, service, method, path, start, err)
	}

	req, err := http.NewRequestWithContext(ctx, method, service.Url+rest, bytes.NewReader(c.Body()))
	if err != nil {
		return fail(err)
	}
	for h, vs := range c.GetReqHeaders() {
		if isHopHeader(h) || isForwardHeader(h) { // drop client-supplied forwarded headers
			continue
		}
		for _, v := range vs {
			req.Header.Add(h, v)
		}
	}
	ip := c.IP()
	req.Header.Set("X-Forwarded-For", ip)
	req.Header.Set("X-Real-IP", ip)
	req.Header.Set("X-Forwarded-Proto", c.Scheme())
	req.Header.Set("X-Forwarded-Host", c.Host())

	resp, err := v2Client.Do(req)
	if err != nil {
		return fail(err)
	}

	isSSE := strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream")
	if !isSSE && resp.ContentLength >= 0 && resp.ContentLength <= maxBuffered {
		defer cancel()
		defer timer.Stop()
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return writeProxyErr(c, service, method, path, start, err)
		}
		copyRespHeaders(c, resp.Header)
		c.Status(resp.StatusCode)
		logV2(c, service, method, path, resp.StatusCode, start, len(body), body)
		return c.Send(body)
	}

	// large / unknown length / SSE: stream
	timer.Stop()
	copyRespHeaders(c, resp.Header)
	c.Set("X-Accel-Buffering", "no")
	c.Status(resp.StatusCode)
	logV2(c, service, method, path, resp.StatusCode, start, -1, nil)

	return c.SendStreamWriter(func(w *bufio.Writer) {
		defer cancel()
		defer resp.Body.Close()
		buf := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := w.Write(buf[:n]); werr != nil || w.Flush() != nil {
					return // client left; cancel() stops the upstream
				}
			}
			if err != nil {
				return
			}
		}
	})
}

func userField(c fiber.Ctx) zap.Field {
	if u, ok := c.Locals("user").(*models.UserData); ok {
		return zap.String("user", u.Username)
	}
	return zap.Skip()
}

func writeProxyErr(c fiber.Ctx, service types.Service, method, path string, start time.Time, err error) error {
	status, msg := fiber.StatusBadGateway, "upstream unavailable"
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		(errors.As(err, &ne) && ne.Timeout()) {
		status, msg = fiber.StatusGatewayTimeout, "upstream timeout"
	}
	handlers.ZapLogger.Error("",
		zap.String("service", service.Service),
		zap.String("method", method),
		zap.String("path", path),
		zap.Int("status", status),
		zap.Duration("duration", time.Since(start)),
		zap.Error(err), // real error stays in logs only
		userField(c),
	)
	return c.Status(status).JSON(fiber.Map{"code": status, "status": "error", "message": msg})
}

func logV2(c fiber.Ctx, service types.Service, method, path string, status int, start time.Time, size int, resp []byte) {
	fields := []zap.Field{
		zap.String("service", service.Service),
		zap.String("method", method),
		zap.String("path", path),
		zap.Int("status", status),
		zap.Duration("duration", time.Since(start)),
		zap.Int("response_size", size),
		userField(c),
	}
	if status >= 400 && len(resp) > 0 {
		if len(resp) > logSnippet {
			resp = resp[:logSnippet]
		}
		fields = append(fields, zap.ByteString("response", resp))
	}
	handlers.ZapLogger.Info("", fields...)
}
