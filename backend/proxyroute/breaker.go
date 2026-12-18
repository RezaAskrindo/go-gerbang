package proxyroute

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"go-gerbang/types"

	"github.com/gofiber/contrib/v3/circuitbreaker"
	"github.com/gofiber/fiber/v3"
)

var breakers sync.Map // service name -> *circuitbreaker.CircuitBreaker

func newBreaker() *circuitbreaker.CircuitBreaker {
	return circuitbreaker.New(circuitbreaker.Config{
		FailureThreshold: 7,
		Timeout:          15 * time.Second,
		SuccessThreshold: 4,
		IsFailure: func(c fiber.Ctx, err error) bool {
			return c.Response().StatusCode() >= http.StatusInternalServerError
		},
	})
}

func perServiceBreaker(c fiber.Ctx) error {
	s, ok := c.Locals(svcKey{}).(types.Service)
	if !ok {
		return c.Next()
	}
	v, _ := breakers.LoadOrStore(s.Service, newBreaker())
	return circuitbreaker.Middleware(v.(*circuitbreaker.CircuitBreaker))(c)
}

func CircuitStats(c fiber.Ctx) error {
	out := fiber.Map{}
	breakers.Range(func(k, v any) bool {
		fmt.Print(k.(string))
		out[k.(string)] = v.(*circuitbreaker.CircuitBreaker).GetStateStats()
		return true
	})
	return c.JSON(out)
}
