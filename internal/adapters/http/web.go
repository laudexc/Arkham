package http

import (
	"embed"
	iofs "io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed web/*
var webAssets embed.FS

func registerWeb(router *gin.Engine) {
	assetFS, err := iofs.Sub(webAssets, "web")
	if err != nil {
		panic(err)
	}

	router.GET("/", func(c *gin.Context) {
		payload, readErr := iofs.ReadFile(assetFS, "index.html")
		if readErr != nil {
			c.Status(500)
			return
		}

		c.Data(200, "text/html; charset=utf-8", payload)
	})
	router.StaticFS("/assets", http.FS(assetFS))
}
