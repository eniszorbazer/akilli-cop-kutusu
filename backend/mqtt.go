package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Konular (öneri formundaki gibi): kutu/<id>/doluluk, kutu/<id>/olay, kutu/<id>/durum, kutu/<id>/komut
type Bus struct {
	c     mqtt.Client
	store *Store
}

func startMQTT(cfg Config, store *Store) (*Bus, error) {
	b := &Bus{store: store}
	opts := mqtt.NewClientOptions().
		AddBroker(cfg.MQTTURL).
		SetClientID(fmt.Sprintf("akillicop-backend-%d", time.Now().Unix()%100000)).
		SetUsername(cfg.MQTTUser).
		SetPassword(cfg.MQTTPass).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(3 * time.Second).
		SetOnConnectHandler(func(c mqtt.Client) {
			log.Printf("MQTT bağlandı (%s)", cfg.MQTTURL)
			for _, t := range []string{"kutu/+/doluluk", "kutu/+/olay", "kutu/+/durum"} {
				if tok := c.Subscribe(t, 1, b.handle); tok.Wait() && tok.Error() != nil {
					log.Printf("abone olunamadı %s: %v", t, tok.Error())
				}
			}
		}).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) { log.Printf("MQTT bağlantısı koptu: %v", err) })
	b.c = mqtt.NewClient(opts)
	tok := b.c.Connect()
	if !tok.WaitTimeout(10 * time.Second) {
		log.Printf("MQTT broker'a henüz ulaşılamadı, arka planda denenmeye devam ediliyor")
	} else if tok.Error() != nil {
		return nil, tok.Error()
	}
	return b, nil
}

func (b *Bus) Close() { b.c.Disconnect(250) }

func (b *Bus) Connected() bool { return b.c.IsConnectionOpen() }

func (b *Bus) handle(_ mqtt.Client, m mqtt.Message) {
	parts := strings.Split(m.Topic(), "/")
	if len(parts) != 3 {
		return
	}
	id, kind := parts[1], parts[2]
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	payload := m.Payload()
	switch kind {
	case "doluluk":
		if m.Retained() { // broker'da saklı eski mesaj: kutu şu an çevrimiçi sayılmamalı
			return
		}
		var t Telemetry
		if err := json.Unmarshal(payload, &t); err != nil {
			log.Printf("doluluk mesajı okunamadı (%s): %v", payload, err)
			return
		}
		if t.Esik == 0 {
			t.Esik = 80
		}
		b.store.saveTelemetry(ctx, id, t)
	case "olay":
		var e struct {
			Olay string `json:"olay"`
		}
		if err := json.Unmarshal(payload, &e); err != nil || e.Olay == "" {
			log.Printf("olay mesajı okunamadı (%s)", payload)
			return
		}
		if err := b.store.ensureBin(ctx, id); err != nil {
			return
		}
		var detail map[string]any
		_ = json.Unmarshal(payload, &detail)
		delete(detail, "olay")
		if len(detail) == 0 {
			b.store.addEvent(ctx, id, e.Olay, nil)
		} else {
			b.store.addEvent(ctx, id, e.Olay, detail)
		}
		log.Printf("kutu %s: %s", id, e.Olay)
	case "durum":
		online := strings.TrimSpace(string(payload)) == "cevrimici"
		b.store.setOnline(ctx, id, online)
		log.Printf("kutu %s: %s", id, payload)
	}
}

// Komut: uygulamadan gelir, kutuya iletilir. QoS 1, retain yok (eski komut tekrar çalışmasın).
func (b *Bus) sendCommand(id, komut string, deger *int) error {
	msg := map[string]any{"komut": komut}
	if deger != nil {
		msg["deger"] = *deger
	}
	raw, _ := json.Marshal(msg)
	tok := b.c.Publish("kutu/"+id+"/komut", 1, false, raw)
	if !tok.WaitTimeout(3 * time.Second) {
		return fmt.Errorf("MQTT zaman aşımı")
	}
	return tok.Error()
}
