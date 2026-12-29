@echo off
chcp 65001 >nul
rem Docker'siz calistirma: MQTT broker backend'in icinde acilir, sadece PostgreSQL kurulu olmali.
set EMBED_BROKER=1
set DATABASE_URL=postgres://cop:cop@localhost:5432/cop?sslmode=disable
echo Bu bilgisayarin IP adresi (ayarlar.h icindeki MQTT_HOST bu olacak):
ipconfig | findstr /i "IPv4"
"%~dp0backend.exe"
pause
