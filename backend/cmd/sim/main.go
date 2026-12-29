// Kutu simülatörü: donanım yokken (ya da demoda yedek olarak) ESP32 gibi davranır.
// Yerel:  go run ./cmd/sim -broker tcp://localhost:1883 -id 1
// Sunucu: go run ./cmd/sim -broker ssl://SUNUCU_IP:8883 -kullanici kutu-1 -ca ca.crt   (parola MQTT_PASS'tan okunur)
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	broker := flag.String("broker", "tcp://localhost:1883", "MQTT broker adresi")
	id := flag.String("id", "1", "kutu numarası")
	speed := flag.Float64("hiz", 1, "dolma hızı çarpanı (2 = iki kat hızlı)")
	kullanici := flag.String("kullanici", os.Getenv("MQTT_USER"), "MQTT kullanıcı adı")
	ca := flag.String("ca", os.Getenv("MQTT_CA"), "ssl:// bağlantıda sunucuyu doğrulayan sertifika dosyası")
	flag.Parse()

	base := "kutu/" + *id + "/"
	var mu sync.Mutex
	fill, threshold := 12.0, 80
	lidOpen, manualLock, autoLock := false, false, false
	acikTut := false // uygulamadan açılan kapak "kapat" gelene kadar açık kalır
	var lidUntil time.Time

	opts := mqtt.NewClientOptions().AddBroker(*broker).
		SetClientID(fmt.Sprintf("sim-kutu-%s-%d", *id, time.Now().Unix()%10000)).
		SetKeepAlive(10*time.Second).
		SetWill(base+"durum", "cevrimdisi", 1, true).
		SetUsername(*kullanici).
		SetPassword(os.Getenv("MQTT_PASS")).
		SetAutoReconnect(true)
	if *ca != "" {
		ayar, err := tlsAyari(*ca)
		if err != nil {
			log.Fatal(err)
		}
		opts.SetTLSConfig(ayar)
	}
	pubEvent := func(c mqtt.Client, olay string) {
		raw, _ := json.Marshal(map[string]any{"olay": olay})
		c.Publish(base+"olay", 1, false, raw)
		log.Println("olay:", olay)
	}
	opts.SetOnConnectHandler(func(c mqtt.Client) {
		c.Publish(base+"durum", 1, true, "cevrimici")
		c.Subscribe(base+"komut", 1, func(c mqtt.Client, m mqtt.Message) {
			var k struct {
				Komut string `json:"komut"`
				Deger int    `json:"deger"`
			}
			if json.Unmarshal(m.Payload(), &k) != nil {
				return
			}
			log.Printf("komut: %s %d", k.Komut, k.Deger)
			mu.Lock()
			defer mu.Unlock()
			switch k.Komut {
			case "ac":
				acikTut = true
				if !lidOpen {
					lidOpen = true
					pubEvent(c, "kapak_acildi")
				}
			case "kapat":
				acikTut = false
				if lidOpen {
					lidOpen = false
					pubEvent(c, "kapak_kapandi")
				}
			case "kilitle":
				manualLock = true
				pubEvent(c, "kilitlendi")
			case "kilit_ac":
				kilitliydi := manualLock || autoLock
				manualLock = false
				autoLock = otoKilitKalsin(autoLock, int(fill), threshold)
				if kilitliydi && !autoLock {
					pubEvent(c, "kilit_acildi")
				}
			case "esik":
				threshold = k.Deger
			}
		})
		log.Println("broker'a bağlandı:", *broker)
	})
	c := mqtt.NewClient(opts)
	if tok := c.Connect(); tok.Wait() && tok.Error() != nil {
		log.Fatal(tok.Error())
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	tick := time.NewTicker(2 * time.Second)
	fullSince := time.Time{}
	for {
		select {
		case <-stop:
			c.Publish(base+"durum", 1, true, "cevrimdisi").Wait()
			c.Disconnect(200)
			return
		case <-tick.C:
		}
		mu.Lock()
		locked := manualLock || autoLock
		// rastgele biri yaklaşıp çöp atıyor
		if !lidOpen && rand.Float64() < 0.08 {
			if locked {
				pubEvent(c, "dolu_uyari")
			} else {
				lidOpen, lidUntil = true, time.Now().Add(8*time.Second)
				pubEvent(c, "kapak_acildi")
				fill += (1 + rand.Float64()*4) * *speed
			}
		}
		if lidOpen && !acikTut && time.Now().After(lidUntil) {
			lidOpen = false
			pubEvent(c, "kapak_kapandi")
		}
		fill += 0.05 * *speed
		if fill > 100 {
			fill = 100
		}
		if !autoLock && int(fill) >= threshold {
			autoLock = true
			fullSince = time.Now()
			pubEvent(c, "kilitlendi")
		}
		// dolduktan 90 sn sonra biri boşaltıyor
		if autoLock && time.Since(fullSince) > 90*time.Second {
			fill, autoLock = 5+rand.Float64()*5, false
			pubEvent(c, "kilit_acildi")
		}
		locked = manualLock || autoLock
		depth := 26.0
		msg := map[string]any{
			"yuzde": int(fill), "mesafe": depth * (1 - fill/100), "kilit": locked,
			"kapak": lidOpen, "esik": threshold, "rssi": -55 - rand.Intn(15),
		}
		mu.Unlock()
		raw, _ := json.Marshal(msg)
		c.Publish(base+"doluluk", 0, true, raw)
	}
}
