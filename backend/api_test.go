package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Gerçek yönlendirici; veritabanı ve broker'a bağlı değil, yetki kontrolü onlardan önce çalışmalı.
func denemeSunucusu(t *testing.T, anahtar string) http.Handler {
	t.Helper()
	db, err := pgxpool.New(context.Background(), "postgres://x:x@127.0.0.1:1/x?connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	bus := &Bus{c: mqtt.NewClient(mqtt.NewClientOptions())}
	return newHTTP(":0", &Store{db: db}, bus, anahtar).Handler
}

func kod(h http.Handler, metot, yol, anahtar string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(metot, yol, nil)
	if anahtar != "" {
		r.Header.Set("X-API-Key", anahtar)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAnahtarsizIstekReddedilir(t *testing.T) {
	h := denemeSunucusu(t, "gizli")
	for _, i := range [][2]string{
		{"GET", "/api/kutular"}, {"GET", "/api/kutular/1"}, {"GET", "/api/kutular/1/olaylar"},
		{"GET", "/api/kutular/1/gecmis"}, {"GET", "/api/kutular/1/gunluk"}, {"POST", "/api/kutular/1/komut"},
	} {
		if w := kod(h, i[0], i[1], ""); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: 401 bekleniyordu, %d geldi", i[0], i[1], w.Code)
		}
	}
}

func TestYanlisAnahtarReddedilir(t *testing.T) {
	if w := kod(denemeSunucusu(t, "gizli"), "POST", "/api/kutular/1/komut", "gizl"); w.Code != http.StatusUnauthorized {
		t.Errorf("401 bekleniyordu, %d geldi", w.Code)
	}
}

func TestDogruAnahtarGecer(t *testing.T) {
	// gövde boş olduğu için 400: istek yetki kontrolünü geçip komut işleyicisine ulaştı
	if w := kod(denemeSunucusu(t, "gizli"), "POST", "/api/kutular/1/komut", "gizli"); w.Code != http.StatusBadRequest {
		t.Errorf("400 bekleniyordu, %d geldi", w.Code)
	}
}

func TestAnahtarTanimliDegilseYerelKullanimAcik(t *testing.T) {
	if w := kod(denemeSunucusu(t, ""), "POST", "/api/kutular/1/komut", ""); w.Code != http.StatusBadRequest {
		t.Errorf("400 bekleniyordu, %d geldi", w.Code)
	}
}

// Broker bağlı olmadığı için tanınan komut 502 (kutuya iletilemedi), tanınmayan 400 döner.
func TestKomutlarTaninir(t *testing.T) {
	h := denemeSunucusu(t, "")
	for komut, beklenen := range map[string]int{
		"ac": http.StatusBadGateway, "kapat": http.StatusBadGateway, "kilitle": http.StatusBadGateway,
		"kilit_ac": http.StatusBadGateway, "patlat": http.StatusBadRequest,
	} {
		r := httptest.NewRequest("POST", "/api/kutular/1/komut", strings.NewReader(`{"komut":"`+komut+`"}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != beklenen {
			t.Errorf("%s: %d bekleniyordu, %d geldi", komut, beklenen, w.Code)
		}
	}
}

func TestSaglikAnahtarIstemez(t *testing.T) {
	if w := kod(denemeSunucusu(t, "gizli"), "GET", "/api/saglik", ""); w.Code != http.StatusOK {
		t.Errorf("200 bekleniyordu, %d geldi", w.Code)
	}
}

func TestTarayiciOnIstegiAnahtarBasliginaIzinVerir(t *testing.T) {
	w := kod(denemeSunucusu(t, "gizli"), "OPTIONS", "/api/kutular/1", "")
	if w.Code != http.StatusNoContent {
		t.Errorf("204 bekleniyordu, %d geldi", w.Code)
	}
	if b := w.Header().Get("Access-Control-Allow-Headers"); b != "Content-Type, X-API-Key" {
		t.Errorf("izinli başlıklar yanlış: %q", b)
	}
}
