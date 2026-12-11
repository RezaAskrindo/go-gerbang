package config

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	// coreCPU     = 1   // for VCPU is 1
	MemoryLimit = 128 // for Memory Limit
	AppName     = "GO Gerbang"
	VesionApp   = "1.0.11"
)

// FOR WINDOWS
var BasePath = "."
var PathEnv = BasePath + "env"

// FOR LINUX
// var BasePath = "/home/siasura1/golangapp/" //DOMAINESIA
// var BasePath = "/var/www/services/go-gerbang/" //BIZNET
// var PathEnv = BasePath + ".env"

func Config(key string) string {
	// if err := godotenv.Load(PathEnv); err != nil {
	// For Linux we don't use PathEnv
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file or not define env:%s", key)
	}
	return os.Getenv(key)
}

var ConfigPath = Config("CONFIG_PATH_JSON")

var APP_PORT = Config("PORT_APIGATEWAY")

var AuthTimeCache = 1 * time.Hour
var RefreshAuthTimeCache = 24 * 14 * time.Hour
var CsrfTimeCache = 1 * time.Second

var SecretKey = Config("SECRET_KEY_APIGATEWAY")
var CookieKey = Config("KEY_COOKIE_APIGATEWAY")

// DEV
// var SecureCookies = false //change true to prod false to dev
var CookieSameSite = "Lax"

// PROD
var SecureCookies = Config("SECURE_COOKIES") == "true" //change true to prod false to dev

func GetTrustedOrigins() []string {
	originsStr := Config("TRUSTED_ORIGINS")
	if originsStr == "" {
		return []string{} // or default origins
	}

	origins := strings.Split(originsStr, ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	return origins
}

var BodySizeLimit = 3 * 1024 * 1024
