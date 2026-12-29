// Akıllı Çöp Kutusu – backend
// MQTT'den gelen doluluk/olay/durum mesajlarını PostgreSQL'e yazar, REST API ile mobil uygulamaya sunar,
// uygulamadan gelen komutları MQTT ile kutuya iletir.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Config struct {
	DatabaseURL  string
	MQTTURL      string
	MQTTUser     string
	MQTTPass     string
	HTTPAddr     string
	EmbedBroker  bool
	BrokerAddr   string
	APIKey       string
	OfflineAfter time.Duration
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadConfig() Config {
	return Config{
		DatabaseURL:  env("DATABASE_URL", "postgres://cop:cop@localhost:5432/cop?sslmode=disable"),
		MQTTURL:      env("MQTT_URL", "tcp://localhost:1883"),
		MQTTUser:     env("MQTT_USER", ""),
		MQTTPass:     env("MQTT_PASS", ""),
		HTTPAddr:     env("HTTP_ADDR", ":8080"),
		EmbedBroker:  env("EMBED_BROKER", "0") == "1",
		BrokerAddr:   env("BROKER_ADDR", ":1883"),
		APIKey:       env("API_KEY", ""),
		OfflineAfter: 30 * time.Second,
	}
}

func main() {
	cfg := loadConfig()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.EmbedBroker {
		b, err := startBroker(cfg.BrokerAddr)
		if err != nil {
			log.Fatalf("gömülü MQTT broker başlatılamadı: %v", err)
		}
		defer b.Close()
		log.Printf("gömülü MQTT broker %s adresinde çalışıyor", cfg.BrokerAddr)
	}

	store, err := openStore(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("veritabanına bağlanılamadı: %v", err)
	}
	defer store.Close()
	log.Println("veritabanı hazır")

	bus, err := startMQTT(cfg, store)
	if err != nil {
		log.Fatalf("MQTT'ye bağlanılamadı: %v", err)
	}
	defer bus.Close()

	go store.watchOffline(ctx, cfg.OfflineAfter)

	if cfg.APIKey == "" {
		log.Println("API_KEY tanımlı değil: REST API herkese açık, yalnızca yerel ağda kullanın")
	}
	srv := newHTTP(cfg.HTTPAddr, store, bus, cfg.APIKey)
	go func() {
		log.Printf("REST API %s adresinde", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err.Error() != "http: Server closed" {
			log.Fatalf("HTTP sunucusu: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("kapanıyor")
	shut, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(shut)
}
