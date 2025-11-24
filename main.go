package main

import (
	"flag"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/ubah-ebuka/go_project_boilerplate/config"
	"github.com/ubah-ebuka/go_project_boilerplate/routes"
)

func main() {
	config.LoadEnv()
	config.SetupLogger()
	config.ConnectDB()
	defer config.DisconnectDB()

	seed := flag.Bool("seed", false, "To seed the DB")
	serve := flag.Bool("serve", false, "To serve app")
	flag.Parse()

	if *seed {

	} else if *serve {
		r := gin.Default()

		if config.Env.AppMode == "local" {
			gin.SetMode(gin.DebugMode)
		} else if config.Env.AppMode == "staging" {
			gin.SetMode(gin.TestMode)
		} else {
			gin.SetMode(gin.ReleaseMode)
		}

		r.Use(ginhelmet.Default())
		r.Use(cors.New(config.SetupCors()))

		routes.WebApi(r)

		r.Use(gin.Recovery())
		r.Run()
	}

}
