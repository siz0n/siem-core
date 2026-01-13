package main

import (
	"log"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1) читаем конфиг (env)
	cfg := LoadConfig()

	// 2) подключаемся к MiniDBMS
	db := NewDBClient(cfg.DBHost, cfg.DBPort, cfg.DBName)

	// 3) start router
	r := gin.Default()

	// 4) раздача  файлов (/web/css, /web/js, etc.)

	r.Static("/web", "./web")

	// абсолютный путь к ./web
	webDir, err := filepath.Abs("./web")
	if err != nil {
		log.Fatal(err)
	}

	// 5) корень → логин
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/login")
	})

	//  HTML страницы 

	r.GET("/login", func(c *gin.Context) {
		c.File(filepath.Join(webDir, "html", "login.html"))
	})

	r.GET("/dashboard", func(c *gin.Context) {
		c.File(filepath.Join(webDir, "html", "dashboard.html"))
	})

	r.GET("/events", func(c *gin.Context) {
		c.File(filepath.Join(webDir, "html", "events.html"))
	})

	//  health check 
	// используется login.js для проверки логина
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	//  API (только с BasicAuth) 
	api := r.Group("/api", BasicAuthMiddleware(cfg.User, cfg.Pass))
	{
		RegisterEventsRoutes(api, db)
		RegisterDashboardRoutes(api, db)
	}

	//  старт 
	addr := cfg.HTTPAddr
	if addr == "" {
		addr = ":8080"
	}

	log.Printf(
		"HTTP listening on %s (db tcp %s:%s db=%s)\n",
		addr, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
