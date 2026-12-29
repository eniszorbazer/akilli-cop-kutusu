# Akıllı Çöp Kutusu – kurulum ve çalıştırma

**Ana kurulum sanal sunucuda:** [sunucu/KURULUM.md](sunucu/KURULUM.md) (MQTT TLS + parola, HTTPS + API anahtarı).
Aşağıdaki 0. ve 1. bölümler **yerel yedek** içindir: internet ya da sunucu çalışmazsa aynı ağdaki bilgisayarla demo yapılır.

    ESP32 --Wi-Fi/MQTT--> broker (1883) --> Go backend (8080) --> PostgreSQL
                                                 ^
    Telefon (Expo Go) --------REST---------------+

| Klasör | İçerik |
|---|---|
| `firmware/` | ESP32 yazılımı v0.3 |
| `backend/` | Go (Gin) sunucusu, `cmd/sim` kutu simülatörü |
| `mobil/` | Expo uygulaması |
| `windows/` | Docker olmadan başlatma dosyaları; `backend.exe` ve `simulator.exe` burada derlenir |
| `sunucu/` | Sanal sunucu kurulumu (TLS, parola, HTTPS) |
| `docker-compose.yml` | Yerel yedek: Mosquitto + PostgreSQL + backend, parolasız |

## 0. Ağ (yerel yedek)
Bilgisayar, telefon ve ESP32 **aynı ağda** olmalı. Okul Wi-Fi'ı cihazları birbirinden ayırabilir, bu yüzden
sunumda telefonun hotspot'unu kullanın (2,4 GHz açık olsun). Bilgisayarın IP'si: `ipconfig` -> IPv4 Address.
IP ağ değişince değişir, o zaman `ayarlar.h` güncellenip ESP32'ye yeniden yüklenir.

## 1. Sunucu (yerel yedek, iki yoldan biri)
**A) Docker Desktop varsa:** bu klasörde `docker compose up --build`

**B) Docker yoksa:**
1. PostgreSQL'i kur (postgresql.org), kurulumda sorduğu parolayı not et.
2. pgAdmin -> Query Tool'da `windows/veritabani_kur.sql` içindeki iki satırı **ayrı ayrı** çalıştır.
3. `backend` klasöründe derle: `go build -o ../windows/backend.exe .` ve `go build -o ../windows/simulator.exe ./cmd/sim`
4. `windows/baslat.bat` dosyasına çift tıkla.

Windows Güvenlik Duvarı sorarsa **Özel ve Ortak ağ** için izin ver (portlar: 1883, 8080, 8081).
Kontrol: telefonun tarayıcısında `http://BILGISAYAR_IP:8080/api/saglik` -> `"mqtt":true,"veritabani":true`

## 2. Uygulama
1. Node.js LTS kur; telefona Play Store'dan **Expo Go** yükle.
2. `mobil` klasöründe: `npm install`, sonra `npx expo start`
3. QR kodu Expo Go ile okut. Sanal sunucunun adresi ve anahtarı `mobil/.env` dosyasından uygulamaya gömülür, bir şey yazılmaz.
   Yerel yedeğe geçmek için uygulamada Ayarlar -> Yerel yedek.
   Telefon bilgisayarla aynı Wi-Fi'de olmalı. Kontrol: telefonun tarayıcısında `http://BILGISAYAR_IP:8081/status`
4. ESP32 olmadan denemek için: `windows/simulator.bat`

### Android'e kurulu uygulama (APK, sunum için önerilen)
Expo Go'ya, bilgisayara ve aynı Wi-Fi'ye gerek kalmaz; telefon internetten doğrudan sanal sunucuya bağlanır.
Android Studio ve SDK Manager'dan CMake 4.1.2 kurulu bilgisayarda, `mobil` klasöründe:

    npx expo prebuild --platform android --no-install
    cd android; .\gradlew.bat assembleRelease "-PreactNativeArchitectures=arm64-v8a"

Çıktı: `mobil/android/app/build/outputs/apk/release/app-release.apk`. API anahtarı içindedir, herkese açık yere yüklemeyin.
Emülatörde denemek için komutta `arm64-v8a` yerine `x86_64` yazın.
Kurulu uygulama bilgisayarın adresini bulamaz: yerel yedekte Ayarlar'a `BILGISAYAR_IP:8080` yazıp Kaydet'e basın.
`prebuild`, `package.json` içindeki `android` ve `ios` komutlarını değiştirir; Expo Go için `npx expo start` kullanmaya devam edin.

Bildirimler uygulama açıkken üretilir (yerel bildirim). Uygulama kapalıyken bildirim için Expo development build gerekir.

## 3. ESP32
1. Arduino IDE -> Library Manager: **ESP32Servo** ve **PubSubClient** (Nick O'Leary).
2. `firmware/ayarlar.ornek.h` dosyasını `firmware/akilli_cop_kutusu/ayarlar.h` adıyla kopyala, Wi-Fi adı ve şifresini yaz.
   Sanal sunucu için `sunucu/kur.sh`'in ürettiği `sunucu_ayar.h` dosyasını aynı klasöre koy; yerel yedek için `YEREL_YEDEK 1` yapıp bilgisayarın IP'sini yaz.
3. `akilli_cop_kutusu.ino` dosyasını yükle, Seri Monitör 115200: `MQTT hedefi: ... (TLS)`, `Wi-Fi tamam`, `MQTT tamam` görünmeli.
4. ESP32 bağlıyken simülatörü kapat, ikisi de aynı kutu numarasını kullanır.

## 4. Montajdan sonra kalibrasyon
Kol takılı **değilken** ESP32'yi çalıştır, servo kapalı açıya (`ANGLE_CLOSED`, şu an 0°) gitsin.
**Kola dokunmadan önce Seri Monitör'e `s0` yaz.** Bu, hareket sensörünü devre dışı bırakır; yazmazsan sensör elini görünce
servo kapağı açmaya kalkar. Kart yeniden başlarsa `s0`'ı tekrar yaz. Sonra kolu duvardan dışarı, yaklaşık 28° aşağı bakacak şekilde tak.
**Kolay yol:** `powershell -ExecutionPolicy Bypass -File firmware\servo_ayar.ps1` (Seri Monitör kapalıyken); ok tuşlarıyla gezilir,
K ve A ile kapalı/açık açı `firmware/servo_acilari.txt` dosyasına yazılır. Elle yapmak için: `s3`, `s6`... yazarak kapağın tam açıldığı açıyı **3'er derece** ilerleyerek bul. Bir komut en fazla 5° döndürür, daha
büyük ya da hatalı yazılan açıda servo oynamaz. Açı artınca kapak açılır. 29.12 montajında kol yaklaşık 60° kaymış takıldı: kapalı 0°, açık 71° bulundu; 75°'nin üstü kolu zorlar. Bulduğun iki değeri `ANGLE_CLOSED` ve `ANGLE_OPEN`'a yaz.
`d` komutu mesafeyi verir: kova boşken okunan değer `BIN_DEPTH_CM` olur. `n` normal çalışmaya döndürür.

## API
`GET /api/kutular/1`, `/gecmis?saat=24`, `/gunluk?gun=7`, `/olaylar?limit=30`; `POST /api/kutular/1/komut` `{"komut":"ac"}`

## Bilinen eksikler
Yerel yedek kurulumda MQTT şifresiz ve parolasızdır, yalnızca yerel ağ içindir. REST API'de tek ortak anahtar vardır,
kullanıcı hesabı yoktur. Uygulama kapalıyken bildirim gelmez.
