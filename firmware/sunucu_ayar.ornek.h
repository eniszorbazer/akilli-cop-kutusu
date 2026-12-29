// Sanal sunucu bilgileri. Gerçek dosyayı sunucu/kur.sh üretir, buradaki değerler örnektir.
#pragma once

const char* MQTT_HOST = "SUNUCU_ADRESI";
const int   MQTT_PORT = 8883;                 // TLS
const char* MQTT_USER = "KULLANICI_ADI";
const char* MQTT_PASS = "PAROLA";

// Sunucunun sertifikasını imzalayan kök sertifika. Kart yalnızca bu sertifikayla imzalanmış sunucuya bağlanır.
const char* MQTT_CA = R"(-----BEGIN CERTIFICATE-----
KOK_SERTIFIKA
-----END CERTIFICATE-----
)";
