package proxyroute

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"go-gerbang/config"
	"go-gerbang/handlers"
	"go-gerbang/middleware"
	"go-gerbang/models"
	"go-gerbang/types"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func MainProxyRoutes(app *fiber.App) {
	var err error

	cfg, err := handlers.LoadConfig(config.BasePath + config.ConfigPath)
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	handlers.MapMicroServiceMutex.Lock()
	handlers.MapMicroService = cfg
	handlers.MapMicroServiceMutex.Unlock()

	go handlers.WatchConfigFile(config.BasePath + config.ConfigPath)

	// OLD
	// RegisterRoutes(app)
	// NEW
	RegisterDynamic(app)
}

// NOTE: FOR LOW VPS
var ProxyTransport = &http.Transport{
	MaxConnsPerHost:     250,
	MaxIdleConnsPerHost: 50,
	MaxIdleConns:        100,
	IdleConnTimeout:     50 * time.Second,
	DisableKeepAlives:   false,
	DisableCompression:  true,
}

var ProxyClient = &http.Client{
	Timeout: 20 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
	Transport: ProxyTransport,
}

func RegisterRoutes(app *fiber.App) {
	handlers.MapMicroServiceMutex.RLock()
	defer handlers.MapMicroServiceMutex.RUnlock()

	sort.Slice(handlers.MapMicroService.Services, func(i, j int) bool {
		return len(handlers.MapMicroService.Services[i].Path) > len(handlers.MapMicroService.Services[j].Path)
	})

	for _, service := range handlers.MapMicroService.Services {
		middlewares := []fiber.Handler{}

		if service.CsrfProtection {
			middlewares = append(middlewares, middleware.CsrfProtection)
		}
		if service.AuthProtection {
			middlewares = append(middlewares, middleware.Auth)
		}
		if service.SessionProtection {
			middlewares = append(middlewares, middleware.ValidateSession)
		}
		if *service.LimitBodySize {
			// middlewares = append(middlewares, handlers.MaxBodySize(config.BodySizeLimit))
			middlewares = append(middlewares, handlers.LimitBody(int64((config.BodySizeLimit))))
		}

		// Build args properly
		if len(middlewares) > 0 {
			args := []interface{}{service.Path + "*"}
			for _, m := range middlewares {
				args = append(args, m)
			}
			app.Use(args...)
		}

		// Always add proxy handler
		app.All(service.Path+"*", proxyHandler(service))
	}
}

// USING NET HTTP
func proxyHandler(service types.Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		requestBody := string(c.Body())
		method := c.Method()
		path := c.OriginalURL()

		prefixLen := len(service.Path)
		upstreamURL := service.Url + c.OriginalURL()[prefixLen:]

		// Create HTTP request
		req, err := http.NewRequest(method, upstreamURL, strings.NewReader(requestBody))
		if err != nil {
			return handleProxyError(c, service, method, path, err)
		}

		// Copy headers
		for header, values := range c.GetReqHeaders() {
			for _, value := range values {
				req.Header.Add(header, value)
			}
		}

		// Execute request (automatically follows redirects)
		resp, err := ProxyClient.Do(req)
		if err != nil {
			return handleProxyError(c, service, method, path, err)
		}
		defer resp.Body.Close()

		// Read response body
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return handleProxyError(c, service, method, path, err)
		}

		// Copy response headers
		for key, values := range resp.Header {
			for _, value := range values {
				c.Append(key, value)
			}
		}

		// Set status and response
		c.Status(resp.StatusCode)
		duration := time.Since(start)

		// Logging
		logProxyRequest(service, method, path, resp.StatusCode, duration, requestBody, responseBody, c)

		return c.Send(responseBody)
	}
}

func handleProxyError(c fiber.Ctx, service types.Service, method, path string, err error) error {
	duration := time.Since(time.Time{}) // You might want to track this properly

	userField := zap.Skip()
	if user, ok := c.Locals("user").(*models.UserData); ok {
		userField = zap.String("user", user.Username)
	}

	handlers.ZapLogger.Error("",
		zap.String("service", service.Service),
		zap.String("method", method),
		zap.String("path", path),
		zap.Int("status", fiber.StatusBadGateway),
		zap.Duration("duration", duration),
		zap.Error(err),
		userField,
	)

	return handlers.InternalServerErrorResponse(c, fmt.Errorf("upstream unavailable: %v", err))
}

func logProxyRequest(service types.Service, method, path string, status int, duration time.Duration, reqBody string, respBody []byte, c fiber.Ctx) {
	userField := zap.Skip()
	if user, ok := c.Locals("user").(*models.UserData); ok {
		userField = zap.String("user", user.Username)
	}

	contentType := string(c.Response().Header.ContentType())

	var respLog zap.Field
	if strings.Contains(contentType, "application/json") || strings.HasPrefix(contentType, "text/") {
		maxLen := 1024
		respStr := string(respBody)
		if len(respStr) > maxLen {
			respStr = respStr[:maxLen] + "...(truncated)"
		}
		respLog = zap.String("response", respStr)
	} else {
		respLog = zap.String("response_skipped", "binary or large response")
	}

	handlers.ZapLogger.Info("",
		zap.String("service", service.Service),
		zap.String("method", method),
		zap.String("path", path),
		zap.Int("status", status),
		zap.Duration("duration", duration),
		zap.String("request", reqBody),
		respLog,
		zap.Int("response_size", len(respBody)),
		zap.String("content_type", contentType),
		userField,
	)
}
