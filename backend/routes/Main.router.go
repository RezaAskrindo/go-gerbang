package routes

import (
	"go-gerbang/config"
	"go-gerbang/handlers"
	"go-gerbang/middleware"
	"go-gerbang/services"

	"github.com/gofiber/contrib/v3/monitor"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"
)

var baseConfig = basicauth.Config{
	Users: map[string]string{
		"admin": "{SHA256}ITby5cH1QqwpO5S2UvXJLErtCVlFyVewpW97RXHUNKI=", //@dmin9192
	},
}

func MainRoutes(mainApp *fiber.App) {
	mainApp.Post("/upload-file", middleware.Auth, handlers.LimitBody(50<<20), services.HandleFileUpload)
	mainApp.Post("/config-file", middleware.CsrfProtection, middleware.Auth, handlers.LimitBody(50<<20), services.HandleConfigFile)

	app := mainApp.Group("/")
	// app.Use(handlers.MaxBodySize(config.BodySizeLimit))
	app.Use(handlers.LimitBody(int64(config.BodySizeLimit)))

	app.Get("/check-migration", services.CheckMigrationStatus)

	app.Get("/Configuration/:group", services.GetConfigurationByGroup)

	app.Post("/publish", services.PublishService)
	services.SubscribeEvent()

	// GET CSRF TOKEN
	app.Get("/secure-gateway-c", middleware.CsrfProtection, services.IndexService)
	// app.Get("/secure-gateway-c-cookie", middleware.CsrfProtectionCookies, services.GetCSRFTokenService)

	// AUTH BASE
	app.Get("/debug", basicauth.New(baseConfig), func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"Get-Trusted-Origin": config.GetTrustedOrigins(),
			"Body-Limit":         c.App().Config().BodyLimit,
			"Body-Size-Limit":    config.BodySizeLimit,
			"Secret-Key-Cookies": config.SecretKey,
			"Cookie-Key-Cookies": config.CookieKey,
			"Cookie-Samesite":    config.CookieSameSite,
			"Cookie-Secure":      config.SecureCookies,
			"Request-ID":         c.RequestID(),
			"c.IP()":             c.IP(),                             // Should show real client IP
			"X-Forwarded-For":    c.Get("X-Forwarded-For"),           // Raw header value
			"IsProxyTrusted":     c.IsProxyTrusted(),                 // Should be true
			"RemoteIP":           c.RequestCtx().RemoteIP().String(), // Proxy IP
		})
	})
	app.Get("/migration", basicauth.New(baseConfig), services.MigrationService)
	app.Post("/migration-admin", basicauth.New(baseConfig), services.MigrateAdminUser)

	// SERVICE AUTH with JWT
	app.Get("/test-protect", middleware.Auth, services.ProtectService)

	app.Get("/log-stats-proxy", middleware.Auth, services.GetStatsLogger)
	// MONITOR - HAVE PERFORMANCE ISSUE
	app.Get("/metrics", middleware.Auth, monitor.New(monitor.Config{APIOnly: true}))
	// METRIC ALL - HAVE PERFORMANCE ISSUE
	app.Get("/metrics-all", middleware.Auth, services.MonitorService)
	app.Get("/metrics-jetstream", middleware.Auth, services.JetStreamMetricsHandler)

	app.Get("/info", middleware.CsrfProtection, middleware.Auth, services.InfoService)

	app.Get("/check-local-service", middleware.CsrfProtection, middleware.Auth, services.CheckLocalService)
	app.All("/proxy-local-service", middleware.CsrfProtection, middleware.Auth, services.ProxyLocalService)

	app.Post("/restart", middleware.CsrfProtection, middleware.Auth, services.RestartHandler)
	app.Post("/processes/:pid/kill", middleware.CsrfProtection, middleware.Auth, services.KillProcessHandle)

	app.Get("/Configuration/:group/execute", middleware.CsrfProtection, middleware.Auth, services.ConfigExecuteScript)
	app.Post("/Configuration", middleware.CsrfProtection, middleware.Auth, services.UpsertConfiguration)
	app.Delete("/Configuration/:group", middleware.CsrfProtection, middleware.Auth, services.DeleteConfiguration)

	g := app.Group("/jetstream", middleware.CsrfProtection, middleware.Auth)
	g.Post("/streams/:stream/purge", services.PurgeStreamHandler)
	g.Post("/streams/:stream/messages/:seq/retry", services.RetryMessageHandler)
	g.Delete("/streams/:stream/messages/:seq", services.DeleteMessageHandler)
	g.Post("/streams/:stream/consumers/:consumer/reset", services.ResetConsumerHandler)
}
