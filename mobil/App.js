import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useRef, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native';
import { SafeAreaProvider, SafeAreaView } from 'react-native-safe-area-context';
import { adresDuzelt, YEREL } from './src/adres';
import { GOMULU, istek, sunucuOku, sunucuYaz, YEREL_BULUNUR } from './src/api';
import { bildir, bildirimHazirla } from './src/bildirim';
import { GecmisGrafigi, GunlukCubuklar, KutuCizimi } from './src/Cizimler';
import { R, seviyeRengi } from './src/tema';

const KUTU = '/kutular/1';
const OLAY_ADI = {
  kapak_acildi: 'Kapak açıldı',
  kapak_kapandi: 'Kapak kapandı',
  kilitlendi: 'Kapak kilitlendi',
  kilit_acildi: 'Kilit açıldı',
  dolu_uyari: 'Dolu kutuya yaklaşıldı',
  cevrimici: 'Cihaz bağlandı',
  cevrimdisi: 'Cihazın bağlantısı koptu',
};
const KOMUT_ADI = { ac: 'kapağı aç', kapat: 'kapağı kapat', kilitle: 'kilitle', kilit_ac: 'kilidi aç', esik: 'eşik' };

function olayMetni(o) {
  if (o.olay !== 'komut_gonderildi') return OLAY_ADI[o.olay] || o.olay;
  const k = o.detay || {};
  return `Uygulamadan komut: ${KOMUT_ADI[k.komut] || k.komut}${k.deger ? ` %${k.deger}` : ''}`;
}

function sureMetni(saat) {
  if (saat < 1) return `≈ ${Math.max(1, Math.round(saat * 60))} dakika`;
  if (saat < 48) return `≈ ${Math.round(saat)} saat`;
  return `≈ ${Math.round(saat / 24)} gün`;
}

function Dugme({ ad, onPress, pasif, ana }) {
  return (
    <Pressable
      accessibilityRole="button"
      disabled={pasif}
      onPress={onPress}
      style={({ pressed }) => [s.dugme, ana && s.dugmeAna, pasif && { opacity: 0.4 }, pressed && { opacity: 0.7 }]}
    >
      <Text style={[s.dugmeYazi, ana && { color: '#fff' }]}>{ad}</Text>
    </Pressable>
  );
}

function Ekran() {
  const [sunucu, setSunucu] = useState(null); // { adres, anahtar }
  const [taslak, setTaslak] = useState({ adres: '', anahtar: '' });
  const [ayar, setAyar] = useState(false);
  const [veri, setVeri] = useState(null);
  const [hata, setHata] = useState(null);
  const [mesaj, setMesaj] = useState(null);
  const [saat, setSaat] = useState(24);
  const [gecmis, setGecmis] = useState([]);
  const [gunluk, setGunluk] = useState([]);
  const [olaylar, setOlaylar] = useState([]);
  const [esikTaslak, setEsikTaslak] = useState(null);
  const onceki = useRef(null);

  useEffect(() => {
    bildirimHazirla();
    sunucuOku().then((a) => {
      setSunucu(a);
      setTaslak(a);
    });
  }, []);

  const sunucuKaydet = async (adres, anahtar) => {
    const yeni = await sunucuYaz({ adres, anahtar: anahtar.trim() });
    onceki.current = null;
    setSunucu(yeni);
    setTaslak(yeni);
  };

  // Canlı durum: 2 saniyede bir
  useEffect(() => {
    if (!sunucu) return;
    let bitti = false;
    let zaman;
    const dongu = async () => {
      try {
        const d = await istek(sunucu, KUTU);
        if (bitti) return;
        setVeri(d);
        setHata(null);
        const k = d.kutu;
        const o = onceki.current;
        if (o) {
          if (o.yuzde < o.esik && k.yuzde >= k.esik) bildir('Çöp kutusu doldu', `Doluluk %${k.yuzde}. Kapak kilitlendi.`);
          if (o.yuzde < 95 && k.yuzde >= 95) bildir('Çöp kutusu taşıyor', `Doluluk %${k.yuzde}. Boşaltılması gerekiyor.`);
          if (o.cevrimici && !k.cevrimici) bildir('Cihaz çevrimdışı', 'Çöp kutusundan veri gelmiyor.');
        }
        onceki.current = k;
      } catch (e) {
        if (bitti) return;
        if (e.kod === 404) {
          setHata(null);
          setVeri(null);
        } else if (e.kod === 401) setHata('API anahtarı yanlış ya da eksik');
        else setHata(e.name === 'AbortError' ? 'Sunucu yanıt vermiyor' : 'Sunucuya ulaşılamıyor');
      }
      if (!bitti) zaman = setTimeout(dongu, 2000);
    };
    dongu();
    return () => {
      bitti = true;
      clearTimeout(zaman);
    };
  }, [sunucu]);

  // Grafikler ve olaylar: 5 saniyede bir
  const detay = useCallback(async () => {
    if (!sunucu) return;
    try {
      const [g, d, o] = await Promise.all([
        istek(sunucu, `${KUTU}/gecmis?saat=${saat}`),
        istek(sunucu, `${KUTU}/gunluk?gun=7`),
        istek(sunucu, `${KUTU}/olaylar?limit=12`),
      ]);
      setGecmis(g || []);
      setGunluk(d || []);
      setOlaylar(o || []);
    } catch {} // bağlantı hatasını canlı döngü zaten gösteriyor
  }, [sunucu, saat]);
  useEffect(() => {
    detay();
    const t = setInterval(detay, 5000);
    return () => clearInterval(t);
  }, [detay]);

  useEffect(() => {
    if (!mesaj) return;
    const t = setTimeout(() => setMesaj(null), 3000);
    return () => clearTimeout(t);
  }, [mesaj]);

  const komut = async (ad, deger) => {
    try {
      await istek(sunucu, `${KUTU}/komut`, { komut: ad, deger });
      setMesaj('Komut kutuya gönderildi');
      setEsikTaslak(null);
      detay();
    } catch (e) {
      setMesaj(`Gönderilemedi: ${e.message}`);
    }
  };

  const k = veri?.kutu;
  const bagli = !hata && !!k?.cevrimici;
  const esik = k?.esik ?? 80;
  const yeniEsik = esikTaslak ?? esik;
  const dolu = k?.yuzde != null && k.yuzde >= esik;
  const durum = hata
    ? hata
    : !k
      ? 'Kutudan henüz veri gelmedi'
      : !k.cevrimici
        ? 'Çevrimdışı, son bilinen değerler'
        : 'Çevrimiçi';

  return (
    <SafeAreaView style={s.ekran}>
      <StatusBar style="dark" />
      <ScrollView contentContainerStyle={s.icerik} keyboardShouldPersistTaps="handled">
        <View style={s.ust}>
          <View style={{ flex: 1 }}>
            <Text style={s.baslik}>Akıllı çöp kutusu</Text>
            <View style={s.satir}>
              <View style={[s.nokta, { backgroundColor: bagli ? R.yesil : R.kirmizi }]} />
              <Text style={s.soluk}>{durum}</Text>
            </View>
          </View>
          <Pressable accessibilityRole="button" onPress={() => setAyar(!ayar)} style={s.ayarDugme}>
            <Text style={s.dugmeYazi}>{ayar ? 'Kapat' : 'Ayarlar'}</Text>
          </Pressable>
        </View>

        {(ayar || (hata && !GOMULU.adres)) && (
          <View style={s.kart}>
            <Text style={s.kartBaslik}>Sunucu adresi</Text>
            <Text style={s.soluk}>Sanal sunucunun https adresi ya da aynı ağdaki bilgisayar (örnek: 192.168.1.5:8080).</Text>
            <TextInput
              accessibilityLabel="Sunucu adresi"
              value={taslak.adres}
              onChangeText={(adres) => setTaslak({ ...taslak, adres })}
              autoCapitalize="none"
              autoCorrect={false}
              keyboardType="url"
              style={s.girdi}
            />
            <Text style={s.kartBaslik}>API anahtarı</Text>
            <Text style={s.soluk}>Yerel bilgisayarda boş bırak.</Text>
            <TextInput
              accessibilityLabel="API anahtarı"
              value={taslak.anahtar}
              onChangeText={(anahtar) => setTaslak({ ...taslak, anahtar })}
              autoCapitalize="none"
              autoCorrect={false}
              secureTextEntry
              style={s.girdi}
            />
            <View style={s.dugmeler}>
              <Dugme
                ana
                ad="Kaydet"
                onPress={() => {
                  sunucuKaydet(adresDuzelt(taslak.adres), taslak.anahtar);
                  setAyar(false);
                }}
              />
              {!GOMULU.adres ? (
                <Dugme ad="Otomatik bul" onPress={() => sunucuKaydet('', taslak.anahtar)} />
              ) : sunucu?.adres === GOMULU.adres ? (
                YEREL_BULUNUR && <Dugme ad="Yerel yedek" onPress={() => sunucuKaydet(YEREL, '')} />
              ) : (
                <Dugme ad="Sanal sunucu" onPress={() => sunucuKaydet('', '')} />
              )}
            </View>
          </View>
        )}

        <View style={[s.kart, s.ana, !bagli && { opacity: 0.6 }]}>
          <KutuCizimi yuzde={k?.yuzde} esik={esik} kapak={k?.kapak} />
          <View style={{ flex: 1 }}>
            <Text style={[s.yuzde, k?.yuzde != null && { color: seviyeRengi(k.yuzde, esik) }]}>
              {k?.yuzde != null ? `%${k.yuzde}` : '–'}
            </Text>
            <Text style={s.anaMetin}>{k?.yuzde == null ? 'Veri bekleniyor' : dolu ? 'Kutu dolu' : 'dolu'}</Text>
            <View style={s.bilgi}>
              <Text style={s.soluk}>Kapak</Text>
              <Text style={s.deger}>{!k ? '–' : k.kapak ? 'Açık' : k.kilit ? 'Kilitli' : 'Kapalı'}</Text>
            </View>
            <View style={s.bilgi}>
              <Text style={s.soluk}>Dolmasına</Text>
              <Text style={s.deger}>
                {dolu ? 'Doldu' : veri?.dolma_saat != null ? sureMetni(veri.dolma_saat) : 'Hesaplanıyor'}
              </Text>
            </View>
            <View style={s.bilgi}>
              <Text style={s.soluk}>Bugün açılma</Text>
              <Text style={s.deger}>{veri?.bugun_acilma ?? '–'}</Text>
            </View>
          </View>
        </View>

        <View style={s.dugmeler}>
          <Dugme
            ana
            ad={k?.kapak ? 'Kapağı kapat' : 'Kapağı aç'}
            pasif={!bagli}
            onPress={() => komut(k?.kapak ? 'kapat' : 'ac')}
          />
          <Dugme
            ad={k?.kilit ? 'Kilidi aç' : 'Kilitle'}
            pasif={!bagli || dolu}
            onPress={() => komut(k?.kilit ? 'kilit_ac' : 'kilitle')}
          />
        </View>
        {(mesaj || (dolu && bagli)) && (
          <Text style={s.mesaj}>{mesaj || 'Kutu doluyken kilit, boşaltılınca kendiliğinden açılır.'}</Text>
        )}

        <View style={s.kart}>
          <View style={s.kartUst}>
            <Text style={s.kartBaslik}>Doluluk geçmişi (%)</Text>
            <View style={s.secici}>
              {[
                [24, '24 saat'],
                [168, '7 gün'],
              ].map(([v, ad]) => (
                <Pressable key={v} accessibilityRole="button" onPress={() => setSaat(v)} style={[s.sec, saat === v && s.secili]}>
                  <Text style={[s.secYazi, saat === v && { color: '#fff' }]}>{ad}</Text>
                </Pressable>
              ))}
            </View>
          </View>
          <GecmisGrafigi noktalar={gecmis} saat={saat} esik={esik} />
        </View>

        <View style={s.kart}>
          <Text style={s.kartBaslik}>Günlük kapak açılma</Text>
          <GunlukCubuklar gunler={gunluk} />
        </View>

        <View style={s.kart}>
          <Text style={s.kartBaslik}>Kilit eşiği</Text>
          <Text style={s.soluk}>Doluluk bu değere gelince kapak kilitlenir ve bildirim gelir.</Text>
          <View style={s.esik}>
            <Dugme ad="−5" pasif={!bagli || yeniEsik <= 30} onPress={() => setEsikTaslak(Math.max(30, yeniEsik - 5))} />
            <Text style={s.esikDeger}>%{yeniEsik}</Text>
            <Dugme ad="+5" pasif={!bagli || yeniEsik >= 95} onPress={() => setEsikTaslak(Math.min(95, yeniEsik + 5))} />
            <Dugme ana ad="Uygula" pasif={!bagli || yeniEsik === esik} onPress={() => komut('esik', yeniEsik)} />
          </View>
        </View>

        <View style={s.kart}>
          <Text style={s.kartBaslik}>Son olaylar</Text>
          {olaylar.length === 0 && <Text style={s.soluk}>Henüz olay yok.</Text>}
          {olaylar.map((o) => (
            <View key={o.zaman + o.olay} style={s.olay}>
              <Text style={s.olaySaat}>
                {new Date(o.zaman).toTimeString().slice(0, 8)}
              </Text>
              <Text style={s.olayAd}>{olayMetni(o)}</Text>
            </View>
          ))}
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

export default function App() {
  return (
    <SafeAreaProvider>
      <Ekran />
    </SafeAreaProvider>
  );
}

const s = StyleSheet.create({
  ekran: { flex: 1, backgroundColor: R.zemin },
  icerik: { padding: 16, gap: 14, paddingBottom: 40, width: '100%', maxWidth: 560, alignSelf: 'center' },
  ust: { flexDirection: 'row', alignItems: 'center', gap: 12 },
  baslik: { fontSize: 24, fontWeight: '700', color: R.yazi },
  satir: { flexDirection: 'row', alignItems: 'center', gap: 7, marginTop: 3 },
  nokta: { width: 9, height: 9, borderRadius: 5 },
  soluk: { color: R.soluk, fontSize: 14 },
  ayarDugme: { minHeight: 44, justifyContent: 'center', paddingHorizontal: 8 },
  kart: { backgroundColor: R.kart, borderRadius: 14, padding: 16, gap: 10 },
  kartUst: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
  kartBaslik: { fontSize: 16, fontWeight: '600', color: R.yazi },
  ana: { flexDirection: 'row', alignItems: 'center', gap: 16 },
  yuzde: { fontSize: 52, fontWeight: '800', color: R.soluk, letterSpacing: -1 },
  anaMetin: { fontSize: 16, color: R.yazi, marginTop: -4, marginBottom: 8 },
  bilgi: { borderTopWidth: 1, borderTopColor: R.cizgi, paddingVertical: 6 },
  deger: { fontSize: 16, fontWeight: '600', color: R.yazi },
  dugmeler: { flexDirection: 'row', gap: 10 },
  dugme: {
    flexGrow: 1,
    minHeight: 48,
    paddingHorizontal: 14,
    borderRadius: 12,
    borderWidth: 1.5,
    borderColor: R.govde,
    alignItems: 'center',
    justifyContent: 'center',
  },
  dugmeAna: { backgroundColor: R.govde },
  dugmeYazi: { fontSize: 16, fontWeight: '600', color: R.govde },
  mesaj: { textAlign: 'center', color: R.yazi, fontSize: 14 },
  secici: { flexDirection: 'row', borderRadius: 10, backgroundColor: R.zemin, padding: 3 },
  sec: { minHeight: 36, paddingHorizontal: 12, borderRadius: 8, justifyContent: 'center' },
  secili: { backgroundColor: R.govde },
  secYazi: { fontSize: 13, fontWeight: '600', color: R.govde },
  esik: { flexDirection: 'row', alignItems: 'center', gap: 10 },
  esikDeger: { fontSize: 22, fontWeight: '700', color: R.yazi, minWidth: 62, textAlign: 'center' },
  girdi: { borderWidth: 1.5, borderColor: R.cizgi, borderRadius: 10, padding: 12, fontSize: 16, color: R.yazi },
  olay: { flexDirection: 'row', gap: 12, borderTopWidth: 1, borderTopColor: R.cizgi, paddingTop: 9 },
  olaySaat: { color: R.soluk, fontSize: 14, fontVariant: ['tabular-nums'] },
  olayAd: { color: R.yazi, fontSize: 14, flex: 1 },
});
