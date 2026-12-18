package proxyroute

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"go-gerbang/config"
	"go-gerbang/handlers"
	"go-gerbang/middleware"
	"go-gerbang/types"

	"github.com/gofiber/fiber/v3"
)

type svcKey struct{}
type routeTable struct{ services []types.Service }

var table atomic.Pointer[routeTable]

func BuildTable(services []types.Service) {
	cp := append([]types.Service(nil), services...) // sort a copy, not the shared slice
	sort.SliceStable(cp, func(i, j int) bool { return len(cp[i].Path) > len(cp[j].Path) })
	table.Store(&routeTable{services: cp})
}

func pathMatches(path, prefix string) bool {
	p := strings.TrimSuffix(prefix, "/")
	return path == p || strings.HasPrefix(path, p+"/")
}

func resolveService(c fiber.Ctx) error {
	if t := table.Load(); t != nil {
		path := c.Path()
		for _, s := range t.services {
			if pathMatches(path, s.Path) {
				c.Locals(svcKey{}, s)
				break
			}
		}
	}
	return c.Next()
}

// runs mw only when the matched service enables it; mw calls c.Next() itself
func gate(on func(types.Service) bool, mw fiber.Handler) fiber.Handler {
	return func(c fiber.Ctx) error {
		if s, ok := c.Locals(svcKey{}).(types.Service); ok && on(s) {
			return mw(c)
		}
		return c.Next()
	}
}

func dynamicProxy(c fiber.Ctx) error {
	if s, ok := c.Locals(svcKey{}).(types.Service); ok {
		if s.Raw {
			return proxyRaw(c, s)
		}
		return proxyV2(c, s)
	}
	return c.Next()
}

func RegisterDynamic(app *fiber.App) {
	refresh := func() {
		handlers.MapMicroServiceMutex.RLock()
		BuildTable(handlers.MapMicroService.Services)
		handlers.MapMicroServiceMutex.RUnlock()
	}
	refresh()
	go func() { // simple reload; or call refresh() from WatchConfigFile and drop this
		for range time.Tick(5 * time.Second) {
			refresh()
		}
	}()

	app.Use(resolveService)
	app.Use(perServiceBreaker)
	app.Use(gate(func(s types.Service) bool { return s.CsrfProtection }, middleware.CsrfProtection))
	app.Use(gate(func(s types.Service) bool { return s.AuthProtection }, middleware.Auth))
	app.Use(gate(func(s types.Service) bool { return s.SessionProtection }, middleware.ValidateSession))
	// app.Use(gate(func(s types.Service) bool { return s.LimitBodySize == nil || *s.LimitBodySize }, handlers.MaxBodySize(config.BodySizeLimit)))
	app.Use(gate(func(s types.Service) bool { return s.LimitBodySize == nil || *s.LimitBodySize }, limitBody(int64(config.BodySizeLimit))))
	app.Use(dynamicProxy)
}

func limitBody(max int64) fiber.Handler {
	return func(c fiber.Ctx) error {
		rq := c.Request()
		tooBig := false
		if rq.IsBodyStream() {
			cl := rq.Header.ContentLength() // -1 = chunked, unknown
			tooBig = cl < 0 || int64(cl) > max
		} else {
			tooBig = int64(len(rq.Body())) > max
		}
		if tooBig {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"code": 413, "status": "error", "message": "request body too large"})
		}
		return c.Next()
	}
}

func ScopeIdempotencyKey(c fiber.Ctx) error {
	if k := c.Get("Gerbang-Idempotency-Key"); k != "" {
		sum := sha256.Sum256([]byte(c.Get("Authorization") + "|" +
			string(c.Request().Header.Peek("Cookie")) + "|" + k))
		c.Request().Header.Set("Gerbang-Idempotency-Key", hex.EncodeToString(sum[:18]))
	}
	return c.Next()
}

func IsProxied(path string) bool {
	t := table.Load()
	if t == nil {
		return false
	}
	for _, s := range t.services {
		if pathMatches(path, s.Path) {
			return true
		}
	}
	return false
}
