package config

import (
	"time"

	"github.com/gin-contrib/cors"
)

func SetupCors() cors.Config {
	return cors.Config{
		AllowOrigins:     []string{Env.AppFrontendUrl},
		AllowMethods:     []string{"GET", "POST"},
		AllowHeaders:     []string{"Origin", "Accept", "X-XSRF-TOKEN", "Content-Length", "Content-Type", "Authorization"},
		AllowCredentials: true,
		ExposeHeaders:    []string{"Content-Length"},
		MaxAge:           12 * time.Hour,
	}
}
