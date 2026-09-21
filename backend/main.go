package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ichibango-backend/internal/admin"
	"ichibango-backend/internal/config"
	"ichibango-backend/internal/db"
	"ichibango-backend/internal/handlers"
	"ichibango-backend/internal/middleware"
	"ichibango-backend/internal/response"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	if err := db.Seed(database); err != nil {
		log.Fatalf("failed to seed database: %v", err)
	}

	r := gin.Default()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("invalid TRUSTED_PROXIES: %v", err)
	}

	authHandler := handlers.NewAuthHandler(database, cfg.JWTSecret)
	drawHandler := handlers.NewDrawHandler(database, cfg.JWTSecret)
	prizeHandler := handlers.NewPrizeHandler(database)
	productHandler := handlers.NewProductHandler(database)
	prizeBoxHandler := handlers.NewPrizeBoxHandler(database)
	shopHandler := handlers.NewShopHandler(database)
	leaderboardHandler := handlers.NewLeaderboardHandler(database)
	dailyTaskHandler := handlers.NewDailyTaskHandler(database)
	topupHandler := handlers.NewTopupHandler(database, cfg)

	api := r.Group("/api")
	api.Use(middleware.RequireJSON())
	{
		api.GET("/health", func(c *gin.Context) {
			response.OK(c, "服務正常", gin.H{"status": "ok"})
		})

		api.POST("/register", middleware.RateLimit(10, 10*time.Minute), authHandler.Register) //註冊
		api.POST("/login", middleware.RateLimit(20, time.Minute), authHandler.Login) //登入
		api.POST("/logout", authHandler.Logout) ///登出
		api.GET("/products", productHandler.List) //查詢首頁全部商品與庫存
		api.GET("/products/:id", productHandler.Get) //查詢單一商品
		api.GET("/products/:id/prizes", prizeHandler.ListForProduct) //查詢該商品全部獎項
		api.GET("/products/:id/slots", productHandler.ListTakenSlots) //查詢該商品獎項哪些被抽走
		api.GET("/shop/items", shopHandler.List) //查詢商城商品	
		api.GET("/shop/items/:id", shopHandler.GetItem) //查詢商城商品詳細資訊
		api.GET("/leaderboard/weekly", leaderboardHandler.WeeklyTop) //查詢排行榜
		api.GET("/draws/recent", leaderboardHandler.RecentDraws) //查詢最近抽獎紀錄

		authorized := api.Group("/")
		authorized.Use(middleware.AuthRequired(cfg.JWTSecret))
		{
			authorized.GET("/me", authHandler.Me) //查詢個人資料
			authorized.PUT("/me", authHandler.UpdateProfile) //更新個人資料
			authorized.PUT("/me/password", authHandler.ChangePassword) //更新密碼
			authorized.GET("/me/prizes", prizeBoxHandler.List) //查詢個人賞品盒
			authorized.GET("/me/prizes/shipped", prizeBoxHandler.ListShipped) //查詢個人已出貨獎項
			authorized.POST("/me/shipments", prizeBoxHandler.CreateShipment) //新增出貨資訊
			authorized.GET("/me/shipments/:id", prizeBoxHandler.GetShipment) //查詢寄送單詳情
			authorized.GET("/me/shop-redemptions", shopHandler.MyRedemptions) //查詢個人商城兌換紀錄
			authorized.GET("/me/daily-tasks", dailyTaskHandler.Status) //查詢個人每日任務狀態
			authorized.POST("/me/daily-tasks/checkin", dailyTaskHandler.Checkin) //簽到
			authorized.POST("/me/daily-tasks/claim-spend-tier", dailyTaskHandler.ClaimSpendTier) //領取每日消費任務獎勵
			authorized.POST("/products/:id/draw", drawHandler.Draw) //抽獎
			authorized.POST("/products/:id/draw-batch", drawHandler.DrawBatch) //批量抽獎
			authorized.POST("/shop/items/:id/redeem", shopHandler.Redeem) //商城兌換
			authorized.POST("/topup/orders", topupHandler.CreateOrder) //建立儲值訂單
			authorized.GET("/topup/orders/:id", topupHandler.GetOrder) //查詢儲值訂單狀態
			authorized.GET("/me/topup-orders", topupHandler.ListMyOrders) //查詢個人儲值紀錄
		}
	}

	r.POST("/webhooks/ecpay", topupHandler.ECPayNotify)

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("failed to create upload dir: %v", err)
	}
	uploads := r.Group("/uploads", func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-cache")
	})
	uploads.Static("/", cfg.UploadDir) //後台上傳的圖片

	admin.New(database, cfg.JWTSecret, cfg.UploadDir).Register(r) //後台管理介面

	if cfg.WebDir != "" {
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				response.Error(c, http.StatusNotFound, "not found")
				return
			}

			cleanPath := filepath.Clean("/" + c.Request.URL.Path)
			fullPath := filepath.Join(cfg.WebDir, cleanPath)

			if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
				c.File(fullPath)
				return
			}
			c.File(filepath.Join(cfg.WebDir, "index.html"))
		})
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("server listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
