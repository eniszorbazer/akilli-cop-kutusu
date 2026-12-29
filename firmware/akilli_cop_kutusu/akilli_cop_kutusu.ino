// Akıllı Çöp Kutusu – Bernis / Gömülü Sistemler Final Projesi
// Firmware v0.3 (28.12.2026): v0.2 + hareket sensöründe GPIO kesmesi, ölçümde donanım zamanlayıcısı
// ESP32 WROOM-32D (38 pin) | HC-SR04 | HC-SR501 | MG996R | 3 LED | pasif buzzer modülü (LOW'da öter)
//
// Ağ işleri ayrı bir FreeRTOS görevinde (çekirdek 0) döner: Wi-Fi ya da sunucu kopsa da
// kapak, kilit ve uyarı çalışmaya devam eder. İki taraf sadece kuyruklarla konuşur.
//
// MQTT konuları
//   kutu/1/doluluk  -> {"yuzde":46,"mesafe":20.3,"kilit":false,"kapak":false,"esik":80,"rssi":-61}
//   kutu/1/olay     -> {"olay":"kapak_acildi"}
//   kutu/1/durum    -> cevrimici / cevrimdisi (LWT)
//   kutu/1/komut    <- {"komut":"ac"} | "kapat" | "kilitle" | "kilit_ac" | {"komut":"esik","deger":85}
//
// SERVO AYARI (Seri Monitör 115200, satır sonu "Yeni Satır"):
//   s5   -> servoyu 5 dereceye götür ve orada tut (otomatik kapak durur); bir seferde en fazla 5 derece
//   d    -> mesafeyi yaz
//   n    -> normal çalışmaya dön
//
// Kütüphaneler: ESP32Servo, PubSubClient (Nick O'Leary)

#include <ESP32Servo.h>
#include <Preferences.h>
#include <PubSubClient.h>
#include <WiFi.h>
#include <WiFiClientSecure.h>
#include "ayarlar.h"
#include "mantik.h"

// ---- Pin planı ----
const int PIN_TRIG  = 26;
const int PIN_ECHO  = 34;  // 1k + 2k bölücü üzerinden
const int PIN_PIR   = 35;
const int PIN_SERVO = 13;
const int PIN_LED_G = 25;
const int PIN_LED_Y = 33;
const int PIN_LED_R = 32;
const int PIN_BUZ   = 27;  // modül VCC'si 3V3'te, LOW'da öter

// ---- Kalibrasyon ----
const float BIN_DEPTH_CM    = 26.0;  // kapak kapalıyken sensörden kovanın dibine (29.12: 25,9-26,3 okundu)
const float MIN_DISTANCE_CM = 3.0;   // HC-SR04 kör bölge payı
// 14 mm'lik kolda açık-kapalı farkı ~55 derece. Montajda s komutuyla 3er derece ilerleyip bul, buraya yaz.
// 29.12 montajında ölçüldü. Kapalı konum servonun alt sınırında; açı artınca kapak açılır, 75'in üstüne çıkma.
const int   ANGLE_CLOSED    = 0;
const int   ANGLE_OPEN      = 71;
const int   SERVO_STEP_MS   = 6;     // kapanışta derece başına süre (71 derece ~0,4 sn): kapak kovaya çarpmasın

const int   WARN_PCT        = 50;
const int   ESIK_VARSAYILAN = 80;
const int   UNLOCK_FARK     = 10;    // eşiğin bu kadar altına inince kilit açılır
const unsigned long OPEN_HOLD_MS     = 8000;   // sensörle açılan kapak, son hareketten bu kadar sonra kapanır
const unsigned long KAPAT_BEKLE_MS   = 5000;   // uygulamadan kapatınca sensör bu süre kapağı geri açmaz
const unsigned long KOPUK_MS         = 15000;  // bağlantı bu kadar koparsa uygulamadan açılan kapak da kendisi kapanır
const unsigned long MEASURE_EVERY    = 1000;
const unsigned long SETTLE_MS        = 700;
const unsigned long WARN_COOLDOWN_MS = 8000;
const unsigned long PUBLISH_EVERY    = 5000;
const int           PIR_ONAY_MS      = 20;    // sensörün gerçek çıkışı saniyelerce HIGH kalır

// ---- Görevler arası veri ----
struct Durum { int yuzde; float mesafe; bool kilit; bool kapak; int esik; };
enum KomutTipi { K_AC, K_KAPAT, K_KILITLE, K_KILIT_AC, K_ESIK, K_BIRAK };  // K_BIRAK: ağ görevinden, bağlantı koptu
struct Komut { KomutTipi tip; int deger; };
QueueHandle_t qDurum;   // en güncel durum (uzunluk 1, üstüne yazılır)
QueueHandle_t qOlay;    // const char* (sabit metinler)
QueueHandle_t qKomut;

Servo lid;
Preferences prefs;
int servoAngle = ANGLE_CLOSED;
bool lidOpen = false, autoLock = false, manualLock = false, lastMotion = false, calib = false;
int fillPct = 0, threshold = ESIK_VARSAYILAN;
float distCm = 0;
unsigned long lastMotionMs = 0, lidClosedAtMs = 0, lastWarnMs = 0, kapatildiMs = 0;
bool acikTut = false;  // kapağı uygulama açtı, "kapat" bekleniyor

// ---- Kesme ve zamanlayıcı ----
// Kesme işlevleri yalnızca ana döngüyü uyandırır, asıl iş loop() içinde yapılır.
const uint32_t BIT_HAREKET = 1 << 0;  // hareket sensörünün çıkışı HIGH oldu
const uint32_t BIT_OLCUM   = 1 << 1;  // doluluk ölçümünün zamanı geldi
TaskHandle_t anaGorev;
hw_timer_t*  olcumSayaci;

void IRAM_ATTR uyandir(uint32_t bit) {
  BaseType_t gecis = pdFALSE;
  xTaskNotifyFromISR(anaGorev, bit, eSetBits, &gecis);
  if (gecis) portYIELD_FROM_ISR();
}
void IRAM_ATTR hareketKesmesi() { uyandir(BIT_HAREKET); }
void IRAM_ATTR olcumKesmesi()   { uyandir(BIT_OLCUM); }

bool isLocked() { return autoLock || manualLock; }

void olay(const char* ad) {
  Serial.printf("olay: %s\n", ad);
  xQueueSend(qOlay, &ad, 0);  // ağ yoksa ve kuyruk dolduysa olay atlanır, kutu beklemez
}

void durumYaz() {
  Durum d = { fillPct, distCm, isLocked(), lidOpen, threshold };
  xQueueOverwrite(qDurum, &d);
}

// ================= Ağ görevi =================
#if MQTT_TLS
WiFiClientSecure net;  // sanal sunucu: sertifikası MQTT_CA ile doğrulanır
#else
WiFiClient net;        // yerel yedek: şifresiz
#endif
PubSubClient mqtt(net);
#define KONU(x) "kutu/" KUTU_ID "/" x

void mqttGeldi(char*, byte* payload, unsigned int len) {
  char s[96];
  len = min(len, (unsigned int)sizeof(s) - 1);
  memcpy(s, payload, len);
  s[len] = 0;
  Komut k = { K_AC, 0 };
  if (strstr(s, "\"kilit_ac\""))      k.tip = K_KILIT_AC;
  else if (strstr(s, "\"kilitle\""))  k.tip = K_KILITLE;
  else if (strstr(s, "\"esik\"")) {
    const char* p = strstr(s, "\"deger\"");
    if (!p || !(p = strchr(p, ':'))) return;
    k.tip = K_ESIK;
    k.deger = atoi(p + 1);
    if (k.deger < 30 || k.deger > 95) return;
  }
  else if (strstr(s, "\"kapat\""))    k.tip = K_KAPAT;
  else if (strstr(s, "\"ac\""))       k.tip = K_AC;
  else return;
  xQueueSend(qKomut, &k, 0);
}

void agGorevi(void*) {
  WiFi.mode(WIFI_STA);
  WiFi.setAutoReconnect(true);
  WiFi.begin(WIFI_SSID, WIFI_PASS);
  net.setConnectionTimeout(5000);
#if MQTT_TLS
  net.setCACert(MQTT_CA);
  net.setHandshakeTimeout(15);
#endif
  Serial.printf("MQTT hedefi: %s:%d (%s)\n", MQTT_HOST, MQTT_PORT, MQTT_TLS ? "TLS" : "sifresiz, yerel");
  mqtt.setServer(MQTT_HOST, MQTT_PORT);
  mqtt.setCallback(mqttGeldi);
  mqtt.setKeepAlive(10);
  mqtt.setSocketTimeout(3);
  mqtt.setBufferSize(384);

  String kimlik = "kutu-" KUTU_ID "-" + String((uint32_t)ESP.getEfuseMac(), HEX);
  unsigned long sonWifi = millis(), sonDeneme = 0, sonYayin = 0;
  unsigned long sonBagli = 0;
  bool wifiVar = false, bagliydi = false;
  Durum son = { -1, 0, false, false, 0 };

  for (;;) {
    unsigned long now = millis();
    if (WiFi.status() == WL_CONNECTED && mqtt.connected()) {
      sonBagli = now;
      bagliydi = true;
    } else if (bagliydi && now - sonBagli > KOPUK_MS) {  // "kapat" artık gelemez
      bagliydi = false;
      Komut k = { K_BIRAK, 0 };
      xQueueSend(qKomut, &k, 0);
    }
    if (WiFi.status() != WL_CONNECTED) {
      if (wifiVar) Serial.println("Wi-Fi koptu");
      wifiVar = false;
      if (now - sonWifi > 15000) {
        sonWifi = now;
        Serial.printf("Wi-Fi bekleniyor: %s\n", WIFI_SSID);
        WiFi.disconnect();
        WiFi.begin(WIFI_SSID, WIFI_PASS);
      }
      vTaskDelay(pdMS_TO_TICKS(200));
      continue;
    }
    if (!wifiVar) {
      wifiVar = true;
      Serial.printf("Wi-Fi tamam, IP: %s\n", WiFi.localIP().toString().c_str());
    }
    if (!mqtt.connected()) {
      if (sonDeneme == 0 || now - sonDeneme > 3000) {
        bool ok = mqtt.connect(kimlik.c_str(), MQTT_USER[0] ? MQTT_USER : nullptr, MQTT_USER[0] ? MQTT_PASS : nullptr,
                               KONU("durum"), 1, true, "cevrimdisi");
        sonDeneme = millis();
        if (ok) {
          mqtt.publish(KONU("durum"), "cevrimici", true);
          mqtt.subscribe(KONU("komut"), 1);
          sonYayin = 0;
          Serial.println("MQTT tamam");
        } else {
          Serial.printf("MQTT baglanamadi (%s:%d, kod %d)\n", MQTT_HOST, MQTT_PORT, mqtt.state());
        }
      }
      vTaskDelay(pdMS_TO_TICKS(100));
      continue;
    }

    mqtt.loop();
    char buf[160];
    const char* ad;
    while (xQueueReceive(qOlay, &ad, 0) == pdTRUE) {
      snprintf(buf, sizeof(buf), "{\"olay\":\"%s\"}", ad);
      mqtt.publish(KONU("olay"), buf);
    }
    Durum d;
    if (xQueuePeek(qDurum, &d, 0) == pdTRUE) {
      bool degisti = d.yuzde != son.yuzde || d.kilit != son.kilit || d.kapak != son.kapak || d.esik != son.esik;
      if (degisti || sonYayin == 0 || now - sonYayin > PUBLISH_EVERY) {
        snprintf(buf, sizeof(buf),
                 "{\"yuzde\":%d,\"mesafe\":%.1f,\"kilit\":%s,\"kapak\":%s,\"esik\":%d,\"rssi\":%d}",
                 d.yuzde, d.mesafe, d.kilit ? "true" : "false", d.kapak ? "true" : "false", d.esik, (int)WiFi.RSSI());
        if (mqtt.publish(KONU("doluluk"), buf, true)) { son = d; sonYayin = now; }
      }
    }
    vTaskDelay(pdMS_TO_TICKS(20));
  }
}

// ================= Yerel mantık =================
float readDistanceCm() {
  digitalWrite(PIN_TRIG, LOW);
  delayMicroseconds(2);
  digitalWrite(PIN_TRIG, HIGH);
  delayMicroseconds(10);
  digitalWrite(PIN_TRIG, LOW);
  unsigned long us = pulseIn(PIN_ECHO, HIGH, 30000);
  return us == 0 ? -1 : us * 0.0343f / 2.0f;
}

// 5 ölçümün medyanı
void measure() {
  float v[5];
  int n = 0;
  for (int i = 0; i < 5; i++) {
    float d = readDistanceCm();
    if (d > 0) v[n++] = d;
    delay(30);
  }
  if (n == 0) return;  // ölçüm yoksa son değeri koru
  for (int i = 0; i < n - 1; i++)
    for (int j = i + 1; j < n; j++)
      if (v[j] < v[i]) { float t = v[i]; v[i] = v[j]; v[j] = t; }
  distCm = v[n / 2];
  float filled = BIN_DEPTH_CM - max(distCm, MIN_DISTANCE_CM);
  fillPct = constrain((int)(filled / (BIN_DEPTH_CM - MIN_DISTANCE_CM) * 100.0f + 0.5f), 0, 100);
}

void beep(int times, int onMs = 120, int offMs = 120) {
  for (int t = 0; t < times; t++) {
    for (int i = 0; i < 2 * onMs; i++) {  // 2000 Hz kare dalga
      digitalWrite(PIN_BUZ, LOW);
      delayMicroseconds(250);
      digitalWrite(PIN_BUZ, HIGH);
      delayMicroseconds(250);
    }
    if (offMs > 0) delay(offMs);
  }
}

void showLevel() {
  bool k = isLocked();
  digitalWrite(PIN_LED_R, k);
  digitalWrite(PIN_LED_Y, !k && fillPct >= WARN_PCT);
  digitalWrite(PIN_LED_G, !k && fillPct < WARN_PCT);
}

// Açı, adım sayısına değil geçen süreye göre bulunur: lid.write() her seferinde 20 ms'lik PWM turunun
// bitmesini bekleyebiliyor, derece derece yazınca 71 derece 3 saniye sürüyordu.
void moveServo(int target) {
  int bas = servoAngle;
  unsigned long t0 = millis();
  while (servoAngle != target) {
    delay(10);
    servoAngle = servoAraAci(bas, target, millis() - t0, SERVO_STEP_MS);
    lid.write(servoAngle);
  }
}

void openLid() {
  lid.write(ANGLE_OPEN);  // adımsız: servo kendi en yüksek hızıyla açar, kapanış yumuşak kalır
  servoAngle = ANGLE_OPEN;
  lidOpen = true;
  durumYaz();
  olay("kapak_acildi");
}

void closeLid() {
  moveServo(ANGLE_CLOSED);
  lidOpen = false;
  acikTut = false;
  lidClosedAtMs = millis();
  durumYaz();
  olay("kapak_kapandi");
}

void komutlariIsle() {
  Komut k;
  while (xQueueReceive(qKomut, &k, 0) == pdTRUE) {
    switch (k.tip) {
      case K_AC:  // uzaktan açma kilitliyken de çalışır (kutuyu boşaltmak için)
        acikTut = true;
        if (!lidOpen) openLid();
        break;
      case K_KAPAT:
        if (lidOpen) { closeLid(); kapatildiMs = millis(); }
        break;
      case K_BIRAK:
        if (acikTut) { acikTut = false; lastMotionMs = millis(); }
        break;
      case K_KILITLE:
        if (!manualLock) { manualLock = true; olay("kilitlendi"); beep(1, 80, 0); }
        break;
      case K_KILIT_AC: {  // kutu hâlâ doluysa otomatik kilit kalır
        bool kilitliydi = isLocked();
        manualLock = false;
        autoLock = otoKilitKalsin(autoLock, fillPct, threshold);
        if (kilitliydi && !isLocked()) { olay("kilit_acildi"); beep(1, 60, 0); }
        break;
      }
      case K_ESIK:
        threshold = k.deger;
        prefs.putInt("esik", threshold);
        Serial.printf("Yeni esik: %%%d\n", threshold);
        break;
    }
    showLevel();
    durumYaz();
  }
}

void seriIsle() {
  static String s;
  while (Serial.available()) {
    char c = Serial.read();
    if (c != '\n' && c != '\r') { s += c; continue; }
    if (s.length() == 0) continue;
    if (s[0] == 's') {
      int a;
      calib = true;
      if (servoKomutu(s.c_str(), servoAngle, ANGLE_CLOSED, &a)) {
        moveServo(a);
        Serial.printf("Servo %d derece. Normal calisma icin n yaz.\n", a);
      } else {
        Serial.printf("Gecersiz aci, servo oynamadi. Simdi %d derece, bir seferde en fazla %d derece ilerle.\n",
                      servoAngle, SERVO_ADIM_SINIRI);
      }
    } else if (s[0] == 'd') {
      Serial.printf("Mesafe: %.1f cm\n", readDistanceCm());
    } else if (s[0] == 'n') {
      calib = false;
      closeLid();
      Serial.println("Normal calisma");
    }
    s = "";
  }
}

void setup() {
  pinMode(PIN_BUZ, OUTPUT);
  digitalWrite(PIN_BUZ, HIGH);  // boşta sessiz

  Serial.begin(115200);
  pinMode(PIN_TRIG, OUTPUT);
  digitalWrite(PIN_TRIG, LOW);
  pinMode(PIN_ECHO, INPUT);
  pinMode(PIN_PIR, INPUT);
  pinMode(PIN_LED_G, OUTPUT);
  pinMode(PIN_LED_Y, OUTPUT);
  pinMode(PIN_LED_R, OUTPUT);

  prefs.begin("cop", false);
  threshold = prefs.getInt("esik", ESIK_VARSAYILAN);

  lid.setPeriodHertz(50);
  lid.attach(PIN_SERVO, 500, 2400);
  lid.write(ANGLE_CLOSED);
  lidClosedAtMs = millis();

  qDurum = xQueueCreate(1, sizeof(Durum));
  qOlay  = xQueueCreate(16, sizeof(const char*));
  qKomut = xQueueCreate(8, sizeof(Komut));

  measure();
  autoLock = fillPct >= threshold;
  showLevel();
  durumYaz();
  Serial.printf("Akilli cop kutusu v0.3 hazir. Doluluk %%%d, esik %%%d\n", fillPct, threshold);
  beep(1, 60, 0);

  anaGorev = xTaskGetCurrentTaskHandle();  // setup() ve loop() aynı görevde çalışır
  attachInterrupt(digitalPinToInterrupt(PIN_PIR), hareketKesmesi, RISING);
  olcumSayaci = timerBegin(1000000);       // 1 MHz, yani 1 adım = 1 mikrosaniye
  timerAttachInterrupt(olcumSayaci, olcumKesmesi);
  timerAlarm(olcumSayaci, (uint64_t)MEASURE_EVERY * 1000, true, 0);

  xTaskCreatePinnedToCore(agGorevi, "ag", 12288, nullptr, 1, nullptr, 0);  // TLS el sıkışması yığın ister
}

void loop() {
  static bool olcumZamani = false;
  uint32_t bitler = 0;
  // Kesme gelince hemen uyanır; gelmezse 50 ms'de bir komutlara ve sürelere bakar
  xTaskNotifyWait(0, UINT32_MAX, &bitler, pdMS_TO_TICKS(50));
  if (bitler & BIT_OLCUM) olcumZamani = true;

  seriIsle();
  if (calib) { delay(20); return; }
  komutlariIsle();

  unsigned long now = millis();
  bool motion = digitalRead(PIN_PIR) == HIGH;
  if (motion && !lastMotion) {  // yeni hareket: anlık parazit kapağı açmasın diye bir kez daha bakılır
    delay(PIR_ONAY_MS);
    motion = digitalRead(PIN_PIR) == HIGH;
    now = millis();
  }
  bool motionStarted = motion && !lastMotion;
  lastMotion = motion;
  if (motion) lastMotionMs = now;

  // Doluluk sadece kapak kapalı ve sabitken ölçülür
  if (!lidOpen && now - lidClosedAtMs > SETTLE_MS && olcumZamani) {
    olcumZamani = false;
    measure();
    if (!autoLock && fillPct >= threshold) {
      autoLock = true;
      showLevel();
      olay("kilitlendi");
      beep(3);
    } else if (autoLock && fillPct < threshold - UNLOCK_FARK) {
      autoLock = false;
      showLevel();
      olay("kilit_acildi");
      beep(1, 60, 0);
    }
    showLevel();
    durumYaz();
  }

  // Temassız kapak
  if (motion && !lidOpen && sensorAcabilir(now, kapatildiMs, KAPAT_BEKLE_MS)) {
    if (!isLocked()) {
      openLid();
    } else if (motionStarted && (lastWarnMs == 0 || now - lastWarnMs > WARN_COOLDOWN_MS)) {
      lastWarnMs = now;
      olay("dolu_uyari");
      beep(2, 80, 80);
    }
  }

  if (kapakKapansin(lidOpen, acikTut, millis() - lastMotionMs, OPEN_HOLD_MS)) closeLid();
}
