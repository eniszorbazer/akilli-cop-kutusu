// Ağ ayarları: sadece bu dosyayı değiştir.
#pragma once

const char* WIFI_SSID = "TELEFON_HOTSPOT_ADI";   // 2,4 GHz olmalı, ESP32 5 GHz görmez
const char* WIFI_PASS = "SIFRE";

// Hangi sunucu?
//   0: sanal sunucu, TLS'li. Adres, parola ve sertifika sunucu_ayar.h'den gelir
//      (sunucu/kur.sh üretir, bu klasöre kopyalanır). Dosya yoksa yerel ayar kullanılır.
//   1: yerel yedek, aşağıdaki bilgisayar, şifresiz.
#define YEREL_YEDEK 0

#if !YEREL_YEDEK && __has_include("sunucu_ayar.h")
#define MQTT_TLS 1
#include "sunucu_ayar.h"
#else
#define MQTT_TLS 0
// Backend'in / Mosquitto'nun çalıştığı bilgisayarın IP adresi (Windows: ipconfig -> IPv4 Address)
const char* MQTT_HOST = "192.168.43.100";
const int   MQTT_PORT = 1883;
const char* MQTT_USER = "";                       // broker'da kullanıcı yoksa boş bırak
const char* MQTT_PASS = "";
#endif

#define KUTU_ID "1"
