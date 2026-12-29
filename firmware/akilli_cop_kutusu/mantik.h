// Donanımdan bağımsız kararlar. Bilgisayarda denenir: firmware/test/mantik_test.cpp
#pragma once
#include <stdlib.h>

// Kalibrasyonda bir komutla en fazla bu kadar dönülür: yanlış yazılan açı kolu kırmasın.
const int SERVO_ADIM_SINIRI = 5;

// "s65" -> hedef = 65. Sayı değilse, 0-180 dışındaysa ya da adım çok büyükse false döner, servo oynamaz.
// Kapalı açıya her yerden dönülür: n komutu ve normal kapanış da oraya gider.
inline bool servoKomutu(const char* s, int simdiki, int kapali, int* hedef) {
  char* son;
  long a = strtol(s + 1, &son, 10);
  if (son == s + 1) return false;
  while (*son == ' ') son++;
  if (*son != 0 || a < 0 || a > 180) return false;
  if (a != kapali && labs(a - simdiki) > SERVO_ADIM_SINIRI) return false;
  *hedef = (int)a;
  return true;
}

// Yumuşak hareket: başladıktan gecenMs sonra servonun olması gereken açı, hedefi aşmaz.
inline int servoAraAci(int bas, int hedef, unsigned long gecenMs, int msDerece) {
  unsigned long yol = (unsigned long)abs(hedef - bas), gidilen = gecenMs / msDerece;
  if (gidilen >= yol) return hedef;
  return hedef > bas ? bas + (int)gidilen : bas - (int)gidilen;
}

// Uygulamadan açılan kapak "kapat" gelene kadar açık tutulur; sensörle açılan, hareket bitince kapanır.
inline bool kapakKapansin(bool acik, bool acikTut, unsigned long hareketsizMs, unsigned long sureMs) {
  return acik && !acikTut && hareketsizMs > sureMs;
}

// Uygulamadan kapatılınca sensör bir süre beklenir, yoksa öndeki el kapağı hemen geri açar.
// kapatildiMs = 0: uygulamadan hiç kapatılmadı.
inline bool sensorAcabilir(unsigned long simdiMs, unsigned long kapatildiMs, unsigned long bekleMs) {
  return kapatildiMs == 0 || simdiMs - kapatildiMs >= bekleMs;
}

// "Kilidi aç" gelince otomatik kilit yalnızca kutu hâlâ doluysa kalır.
inline bool otoKilitKalsin(bool otoKilit, int doluluk, int esik) {
  return otoKilit && doluluk >= esik;
}
