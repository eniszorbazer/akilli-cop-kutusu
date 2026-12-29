#!/usr/bin/env bash
# Parolaları, MQTT sertifikasını ve firmware ayar dosyasını üretir. Bir kez çalıştırılır.
#   bash kur.sh 203.0.113.10       alan adı yoksa: sunucunun IP'si
#   bash kur.sh cop.ornek.com      alan adı varsa (A kaydı bu sunucuyu göstermeli)
set -euo pipefail
cd "$(dirname "$0")"
umask 077

HEDEF="${1:-}"
if [[ "$HEDEF" =~ ^([0-9]{1,3}\.){3}[0-9]{1,3}$ ]]; then
  SAN="IP:$HEDEF"
  ALAN="${HEDEF//./-}.sslip.io"   # IP'yi alan adına çeviren ücretsiz servis; HTTPS sertifikası için gerekli
elif [[ "$HEDEF" =~ ^([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}$ ]]; then
  SAN="DNS:$HEDEF"
  ALAN="$HEDEF"
else
  echo "Kullanım: bash kur.sh SUNUCU_IP   ya da   bash kur.sh ALAN_ADI" >&2
  exit 1
fi
if [[ -e .env || -e gizli || -e uretilen ]]; then
  echo "Kurulum daha önce yapılmış (.env, gizli/ ya da uretilen/ var). Hiçbir şey değiştirilmedi." >&2
  echo "Baştan başlamak yeni parola ve sertifika demektir: ESP32'ye yeniden yükleme gerekir." >&2
  exit 1
fi
for arac in docker openssl; do
  command -v "$arac" >/dev/null || { echo "$arac kurulu değil." >&2; exit 1; }
done
docker info >/dev/null 2>&1 || { echo "Docker'a erişilemiyor (servis kapalı ya da yetki yok, sudo ile deneyin)." >&2; exit 1; }

KUTU_PASS=$(openssl rand -hex 16)
MQTT_BACKEND_PASS=$(openssl rand -hex 16)
DB_PASS=$(openssl rand -hex 16)
API_KEY=$(openssl rand -hex 8)

# Yarıda kalırsa bu çalıştırmada üretilenleri temizle ki yeniden denenebilsin
trap 'echo "Kurulum yarıda kaldı, üretilen dosyalar siliniyor." >&2; rm -rf .env gizli uretilen' ERR

M=gizli/mosquitto
mkdir -p "$M" uretilen

# --- MQTT sertifikası: kendi CA'mız, ESP32 yalnızca buna güvenir (10 yıl) ---
openssl ecparam -name prime256v1 -genkey -noout -out gizli/ca.key
openssl req -x509 -new -key gizli/ca.key -sha256 -days 3650 -out "$M/ca.crt" -config <(cat <<CNF
[req]
distinguished_name = dn
x509_extensions = v3
prompt = no
[dn]
CN = Akilli Cop CA
[v3]
basicConstraints = critical,CA:TRUE
keyUsage = critical,keyCertSign
subjectKeyIdentifier = hash
CNF
)
openssl ecparam -name prime256v1 -genkey -noout -out "$M/sunucu.key"
openssl req -new -key "$M/sunucu.key" -subj "/CN=$HEDEF" -out gizli/sunucu.csr
openssl x509 -req -in gizli/sunucu.csr -CA "$M/ca.crt" -CAkey gizli/ca.key -set_serial "0x$(openssl rand -hex 8)" \
  -sha256 -days 3650 -out "$M/sunucu.crt" 2>/dev/null \
  -extfile <(printf 'basicConstraints=CA:FALSE\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=serverAuth\nsubjectAltName=%s\n' "$SAN")
rm gizli/sunucu.csr

# --- MQTT kullanıcıları (dosyada yalnızca parola özetleri kalır) ---
printf 'kutu-1:%s\nbackend:%s\n' "$KUTU_PASS" "$MQTT_BACKEND_PASS" > "$M/parola"
cp acl "$M/acl"
docker run --rm -v "$PWD/$M:/m" eclipse-mosquitto:2 \
  sh -c 'mosquitto_passwd -U /m/parola && chown -R 1883:1883 /m && chmod 700 /m && chmod 600 /m/*' >/dev/null
docker run --rm -v "$PWD/$M:/m:ro" eclipse-mosquitto:2 cat /m/ca.crt > uretilen/ca.crt

# --- docker compose ayarları ---
cat > .env <<ENV
DB_PASS=$DB_PASS
MQTT_BACKEND_PASS=$MQTT_BACKEND_PASS
API_KEY=$API_KEY
API_SITE=$ALAN
ENV

# --- Bilgisayara alınacak dosyalar ---
cat > uretilen/sunucu_ayar.h <<H
// kur.sh üretti. firmware/akilli_cop_kutusu/ klasörüne kopyala. Parola içerir, paylaşma.
#pragma once
const char* MQTT_HOST = "$HEDEF";
const int   MQTT_PORT = 8883;
const char* MQTT_USER = "kutu-1";
const char* MQTT_PASS = "$KUTU_PASS";
const char* MQTT_CA = R"PEM($(cat uretilen/ca.crt)
)PEM";
H
cat > uretilen/uygulama.env <<E
# kur.sh üretti. mobil/.env olarak kopyala; Expo bu değerleri uygulamaya gömer. Anahtar içerir, paylaşma.
EXPO_PUBLIC_SUNUCU_ADRESI=https://$ALAN
EXPO_PUBLIC_API_ANAHTARI=$API_KEY
E
cat > uretilen/BILGILER.txt <<B
Uygulama -> Ayarlar
  Sunucu adresi : https://$ALAN
  API anahtarı  : $API_KEY

Simülatör (ESP32 kapalıyken, yedek plan)
  Broker        : ssl://$HEDEF:8883
  Kullanıcı     : kutu-1
  Parola        : $KUTU_PASS
B

trap - ERR
if [[ -n "${SUDO_USER:-}" ]]; then chown -R "$SUDO_USER" uretilen; fi

echo "Hazır. Sıradaki adımlar:"
echo "  1. docker compose up -d --build"
echo "  2. uretilen/ klasörünü bilgisayarına al (parola içerir, paylaşma)"
