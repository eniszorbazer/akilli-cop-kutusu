package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func newHTTP(addr string, store *Store, bus *Bus, anahtar string) *http.Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/api/kutular", "/api/kutular/1"}}))
	r.Use(func(c *gin.Context) { // uygulama ve tarayıcıdan erişim için CORS
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	api.GET("/saglik", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c, 2*time.Second)
		defer cancel()
		dbOK := store.db.Ping(ctx) == nil
		c.JSON(http.StatusOK, gin.H{"veritabani": dbOK, "mqtt": bus.Connected(), "zaman": time.Now()})
	})

	// Bundan sonraki bütün yollar anahtar ister; /saglik açık kalır
	api.Use(anahtarKontrol(anahtar))

	api.GET("/kutular", func(c *gin.Context) {
		bins, err := store.listBins(c)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"hata": err.Error()})
			return
		}
		c.JSON(http.StatusOK, bins)
	})

	// Tek kutu: son durum + bugünkü açılma + dolma tahmini
	api.GET("/kutular/:id", func(c *gin.Context) {
		id := c.Param("id")
		b, err := store.getBin(c, id)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"hata": "kutu bulunamadı"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"hata": err.Error()})
			return
		}
		var todayOpens int
		_ = store.db.QueryRow(c, `SELECT count(*) FROM olaylar WHERE kutu_id=$1 AND olay='kapak_acildi' AND zaman::date = current_date`, id).Scan(&todayOpens)
		var hours, rate *float64
		if b.Yuzde != nil {
			hours, rate = store.fillEstimate(c, id, *b.Yuzde, b.Esik)
		}
		c.JSON(http.StatusOK, gin.H{"kutu": b, "bugun_acilma": todayOpens, "dolma_saat": hours, "artis_saatlik": rate})
	})

	api.GET("/kutular/:id/gecmis", func(c *gin.Context) {
		hours := clamp(atoi(c.DefaultQuery("saat", "24"), 24), 1, 24*31)
		pts, err := store.history(c, c.Param("id"), hours)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"hata": err.Error()})
			return
		}
		c.JSON(http.StatusOK, pts)
	})

	api.GET("/kutular/:id/olaylar", func(c *gin.Context) {
		limit := clamp(atoi(c.DefaultQuery("limit", "30"), 30), 1, 500)
		ev, err := store.events(c, c.Param("id"), limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"hata": err.Error()})
			return
		}
		c.JSON(http.StatusOK, ev)
	})

	api.GET("/kutular/:id/gunluk", func(c *gin.Context) {
		days := clamp(atoi(c.DefaultQuery("gun", "7"), 7), 1, 60)
		d, err := store.dailyOpens(c, c.Param("id"), days)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"hata": err.Error()})
			return
		}
		c.JSON(http.StatusOK, d)
	})

	// Komut: {"komut":"ac"} | {"komut":"kapat"} | {"komut":"kilitle"} | {"komut":"kilit_ac"} | {"komut":"esik","deger":85}
	api.POST("/kutular/:id/komut", func(c *gin.Context) {
		var req struct {
			Komut string `json:"komut"`
			Deger *int   `json:"deger"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"hata": "geçersiz istek"})
			return
		}
		switch req.Komut {
		case "ac", "kapat", "kilitle", "kilit_ac":
			req.Deger = nil
		case "esik":
			if req.Deger == nil || *req.Deger < 30 || *req.Deger > 95 {
				c.JSON(http.StatusBadRequest, gin.H{"hata": "eşik 30 ile 95 arasında olmalı"})
				return
			}
		default:
			c.JSON(http.StatusBadRequest, gin.H{"hata": "bilinmeyen komut"})
			return
		}
		id := c.Param("id")
		if err := bus.sendCommand(id, req.Komut, req.Deger); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"hata": "kutuya iletilemedi: " + err.Error()})
			return
		}
		_ = store.ensureBin(c, id)
		store.addEvent(c, id, "komut_gonderildi", req)
		c.JSON(http.StatusOK, gin.H{"tamam": true})
	})

	return &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}
}

// API_KEY tanımlıysa X-API-Key başlığı ona eşit olmalı. Tanımsızsa kontrol yapılmaz (yerel ağ).
func anahtarKontrol(anahtar string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if anahtar != "" && subtle.ConstantTimeCompare([]byte(c.GetHeader("X-API-Key")), []byte(anahtar)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"hata": "API anahtarı yanlış ya da eksik"})
		}
	}
}

func atoi(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
