# Sanal sunucu kurulumu

    ESP32 --MQTT, TLS 8883--> Mosquitto --> Go backend --> PostgreSQL
                                                ^
    Telefon --------HTTPS 443--------> Caddy ---+

Gerekenler: Linux sanal sunucu, Docker (compose eklentisiyle), `openssl`. Alan adı şart değil.
`SUNUCU_IP` ve `KULLANICI` yerine kendi bilgilerinizi yazın.

## 1. Portlar
Sunucu sağlayıcınızın panelindeki güvenlik duvarında **80, 443 ve 8883** (TCP) açık olmalı. 1883, 5432 ve 8080'i açmayın.

## 2. Dosyaları gönder (bilgisayarda, proje klasöründe)
    ssh KULLANICI@SUNUCU_IP "mkdir -p akilli-cop"
    scp -r backend sunucu KULLANICI@SUNUCU_IP:akilli-cop/

## 3. Kur (sunucuda)
    cd akilli-cop/sunucu
    bash kur.sh SUNUCU_IP
    docker compose up -d --build

Alan adınız varsa IP yerine onu yazın (A kaydı sunucuyu göstermeli). `kur.sh` rastgele parolaları ve MQTT
sertifikasını üretir; bir kez çalıştırılır.

Kontrol: `docker compose logs backend` içinde `MQTT bağlandı` ve `veritabanı hazır` görünmeli.

## 4. Üretilen dosyaları al (bilgisayarda)
    scp KULLANICI@SUNUCU_IP:akilli-cop/sunucu/uretilen/sunucu_ayar.h firmware/akilli_cop_kutusu/
    scp -r KULLANICI@SUNUCU_IP:akilli-cop/sunucu/uretilen sunucu/
    cp sunucu/uretilen/uygulama.env mobil/.env

Bu dosyalarda parola ve API anahtarı var: paylaşmayın, slayta koymayın. Projeyi birine verirken `mobil/.env`,
`sunucu/uretilen/` ve `firmware/akilli_cop_kutusu/sunucu_ayar.h` dosyalarını çıkarın.

## 5. Bağla
- **Uygulama:** `mobil/.env` varsa adres ve anahtar uygulamaya gömülür, açılınca kendiliğinden bağlanır. Dosya değişirse
  Expo'yu `npx expo start --clear` ile yeniden başlat.
- **ESP32:** `sunucu_ayar.h` klasördeyse firmware kendiliğinden sanal sunucuya bağlanır. Seri Monitör'de
  `MQTT hedefi: ... (TLS)` ve `MQTT tamam` görünmeli.
- **Simülatör (ESP32 kapalıyken):** `backend` klasöründe, PowerShell:

      $env:MQTT_PASS="BILGILER.txt içindeki parola"
      go run ./cmd/sim -broker ssl://SUNUCU_IP:8883 -kullanici kutu-1 -ca ../sunucu/uretilen/ca.crt -hiz 5

## Sunucuda başka site varsa
80/443'ü o sitenin Caddy'si kullanır, bizim Caddy kapalı kalır.
1. `kur.sh`'ten sonra `.env`'e ekle: `COMPOSE_FILE=docker-compose.yml:docker-compose.ortak.yml` ve `ORTAK_AG=site_dis`
   (sitenin Docker ağı). Sonra `docker compose up -d --build`.
2. Sitenin `Caddyfile`'ına `ADRES { reverse_proxy cop-backend:8080 }` bloğunu ekle ve Caddy'yi `caddy reload` ile yenile.

**Kaldırmak için:** bloğu sitenin `Caddyfile`'ından sil, Caddy'yi yenile, sonra `akilli-cop/sunucu` içinde
`docker compose down -v` (kutunun bütün kayıtlarını siler).

## TLS kartta çalışmazsa (parolalı, şifresiz)
Parola yolda okunabilir hale gelir, yalnızca geçici olarak kullanın.
1. Sunucuda `docker-compose.yml` içinde mosquitto satırını `ports: ["8883:8883", "1883:1883"]` yap, `docker compose up -d` çalıştır,
   güvenlik duvarında 1883'ü aç.
2. `sunucu_ayar.h` içinde `MQTT_PORT` değerini `1883` yap.
3. `ayarlar.h` içinde `#define MQTT_TLS 1` satırını `0` yap, ESP32'ye yükle.

## Yerel yedeğe dönüş
İnternet ya da sunucu çalışmazsa: `ayarlar.h` içinde `YEREL_YEDEK 1` yap, `MQTT_HOST`'a bilgisayarın IP'sini yaz, ESP32'ye
yükle. Bilgisayarda ana klasörde `docker compose up --build`. Uygulamada Ayarlar -> Yerel yedek
(geri dönmek için Sanal sunucu).

## Sorun çıkarsa
| Belirti | Bakılacak yer |
|---|---|
| Uygulama "Sunucuya ulaşılamıyor" | Telefon tarayıcısında `https://.../api/saglik` açılıyor mu? `docker compose logs caddy` sertifika hatası gösteriyor mu? 80 ve 443 açık mı? |
| Uygulama "API anahtarı yanlış ya da eksik" | `mobil/.env` güncel mi? Expo'yu `--clear` ile yeniden başlat; Ayarlar'a elle adres yazıldıysa Sanal sunucu'ya dön |
| Seri Monitör `MQTT baglanamadi ... kod -2` | Sunucuya ulaşılamıyor ya da sertifika uymuyor: 8883 açık mı, `sunucu_ayar.h` güncel mi? |
| Seri Monitör `kod 5` ya da `kod 4` | Kullanıcı adı ya da parola yanlış: `sunucu_ayar.h`'yi yeniden kopyala |
| 80/443 başka bir sitede dolu | Yukarıdaki "Sunucuda başka site varsa" bölümü |

IP değişirse sertifika da değişmeli: `docker compose down`, `.env`, `gizli/` ve `uretilen/` klasörlerini silip 3. adımdan
başlayın. Veritabanı parolası da değişeceği için eski kayıtları silmek gerekir (`docker compose down -v`).
