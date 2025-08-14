package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/qmit-pro/go-example/database"
	"github.com/qmit-pro/go-example/handlers"
)

func main() {
	// 데이터베이스 초기화
	database.InitDB()

	// Gin 모드 설정
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// HTML 템플릿 로드
	r.LoadHTMLGlob("templates/*")

	// CORS 미들웨어 추가
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 기본 라우트
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "사용자 관리 API",
		})
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "OK"})
	})

	// API 라우트 그룹
	api := r.Group("/api")

	// 사용자 관련 라우트
	users := api.Group("/users")
	users.GET("", handlers.GetAllUsers)
	users.GET("/:id", handlers.GetUserByID)
	users.POST("", handlers.CreateUser)
	users.PUT("/:id", handlers.UpdateUser)
	users.DELETE("/:id", handlers.DeleteUser)

	// 서버 포트 설정
	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	r.Run(":" + httpPort)
}
