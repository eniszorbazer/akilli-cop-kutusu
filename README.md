# Akıllı Çöp Kutusu (Bernis)

Doluluğunu kendisi ölçen, kapağını dokunmadan açan ve dolunca telefona haber veren bir çöp kutusu.
Balıkesir Üniversitesi Bilgisayar Mühendisliği, Gömülü Sistemler dersi final projesi (2026).

    HC-SR04, HC-SR501 --> ESP32 --Wi-Fi, MQTT (TLS)--> Mosquitto --> Go backend --> PostgreSQL
                            |                                            ^
                  servo, 3 LED, buzzer          Android uygulaması --HTTPS

- Biri yaklaşınca kapak açılır, 8 saniye hareket olmayınca kapanır. Uygulamadan açılırsa "kapat" komutuna kadar açık kalır.
- Doluluk eşiğe (başlangıçta %80) ulaşınca kapak kilitlenir, uygulama bildirim gösterir.
- Kapak ve kilit kararları kartın üzerinde verilir. İnternet kesilse de kutu çalışır.
- Hareket sensörü GPIO kesmesiyle, saniyelik ölçüm donanım zamanlayıcısıyla başlar. Ağ işleri ayrı bir FreeRTOS görevindedir.

| Klasör | İçerik |
|---|---|
| [`firmware/`](firmware) | ESP32 yazılımı (Arduino), kalibrasyon betikleri ve kart mantığının testi |
| [`backend/`](backend) | Go sunucusu ve kutu simülatörü (`cmd/sim`) |
| [`mobil/`](mobil) | Android uygulaması (React Native, Expo) |
| [`sunucu/`](sunucu) | Sanal sunucu kurulumu: TLS, parola, HTTPS |
| [`baski/`](baski) | 3D baskı dosyaları (STL, STEP) |
| [`windows/`](windows) | Docker olmadan, Windows'ta çalıştırma dosyaları |

## Kurulum
- Sanal sunucu: [sunucu/KURULUM.md](sunucu/KURULUM.md)
- Yerel kurulum, uygulama, kart ve kalibrasyon: [OKU_BENI.md](OKU_BENI.md)

Wi-Fi şifresi, sunucu parolaları, sertifikalar ve API anahtarı depoda yoktur. Örnek ayarlar `firmware/ayarlar.ornek.h` ve
`firmware/sunucu_ayar.ornek.h` dosyalarındadır, gerçeklerini `sunucu/kur.sh` üretir.

## Donanım
| Pin | Bağlantı |
|---|---|
| 26 / 34 | HC-SR04 TRIG / ECHO (ECHO, gerilim bölücüyle 3,3 V'a düşürülür) |
| 35 | HC-SR501 hareket sensörü |
| 13 | MG996R servo |
| 25 / 33 / 32 | Yeşil / sarı / kırmızı LED |
| 27 | Pasif buzzer modülü |

Besleme 5 V, 2 A adaptör. Servo açıları (`ANGLE_CLOSED`, `ANGLE_OPEN`) bu kutunun mekanizmasına göredir, başka bir montajda yeniden ayarlanmalıdır.

## Testler
    cd backend && go test ./...
    cd mobil && node --test "test/*.mjs"
    g++ -std=c++17 firmware/test/mantik_test.cpp -o mantik_test && ./mantik_test
