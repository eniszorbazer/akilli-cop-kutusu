// Çalıştır (g++ olan bir yerde): g++ -std=c++17 -Wall -o t firmware/test/mantik_test.cpp && ./t
#include <cstdio>
#include "../akilli_cop_kutusu/mantik.h"

static const int KAPALI = 62;
static int hata = 0;
static void bekle(bool kosul, const char* ad) {
  printf("%s  %s\n", kosul ? "gecti" : "KALDI", ad);
  if (!kosul) hata++;
}
static bool reddeder(const char* s, int simdiki) {
  int h = -1;
  return !servoKomutu(s, simdiki, KAPALI, &h);
}
static bool gider(const char* s, int simdiki, int beklenen) {
  int h = -1;
  return servoKomutu(s, simdiki, KAPALI, &h) && h == beklenen;
}

int main() {
  bekle(gider("s65", 62, 65), "3 derece ileri gider");
  bekle(gider("s59", 62, 59), "3 derece geri gider");
  bekle(gider("s62", 62, 62), "ayni aci kabul edilir (kalibrasyona giris)");
  bekle(gider("s67", 62, 67), "tam 5 derece kabul edilir");
  bekle(gider("s 65 ", 62, 65), "bosluklar sorun olmaz");
  bekle(gider("s62", 117, 62), "kapali aciya her yerden donulur");
  bekle(reddeder("s68", 62), "6 derece reddedilir");
  bekle(reddeder("s", 62), "sayisiz s reddedilir");
  bekle(reddeder("s6", 62), "eksik yazilan aci reddedilir");
  bekle(reddeder("sil", 3), "harf reddedilir");
  bekle(reddeder("s65x", 62), "sayidan sonra harf reddedilir");
  bekle(reddeder("s-1", 2), "eksi aci reddedilir");
  bekle(reddeder("s181", 179), "180 ustu reddedilir");
  bekle(reddeder("s4294967361", 62), "int tasmasi reddedilir");

  bekle(otoKilitKalsin(true, 80, 80), "doluyken kilit kalir");
  bekle(!otoKilitKalsin(true, 75, 80), "esigin altindayken kullanici kilidi acabilir");
  bekle(!otoKilitKalsin(false, 90, 80), "olmayan oto kilit olusmaz");

  bekle(!kapakKapansin(true, false, 7900, 8000), "sensorle acilan kapak 8 saniye dolmadan kapanmaz");
  bekle(kapakKapansin(true, false, 8001, 8000), "sensorle acilan kapak 8 saniye sonra kapanir");
  bekle(!kapakKapansin(true, true, 600000, 8000), "uygulamadan acilan kapak kendiliginden kapanmaz");
  bekle(!kapakKapansin(false, false, 9000, 8000), "kapali kapak yeniden kapatilmaz");
  bekle(sensorAcabilir(1000, 0, 5000), "uygulamadan hic kapatilmadiysa sensor acar");
  bekle(!sensorAcabilir(14000, 10000, 5000), "uygulamadan kapatinca sensor hemen geri acmaz");
  bekle(sensorAcabilir(15000, 10000, 5000), "5 saniye sonra sensor yeniden acar");

  bekle(servoAraAci(71, 0, 0, 6) == 71, "hareket basinda yerinde");
  bekle(servoAraAci(71, 0, 60, 6) == 61, "kapanirken 60 ms'de 10 derece");
  bekle(servoAraAci(0, 71, 60, 6) == 10, "acilirken 60 ms'de 10 derece");
  bekle(servoAraAci(71, 0, 426, 6) == 0, "71 derece 426 ms'de biter");
  bekle(servoAraAci(71, 0, 90000, 6) == 0, "gec kalinca hedefi asmaz");
  bekle(servoAraAci(5, 5, 10, 6) == 5, "hedefteyken oynamaz");

  printf(hata ? "\n%d test KALDI\n" : "\nhepsi gecti\n", hata);
  return hata ? 1 : 0;
}
