import AsyncStorage from '@react-native-async-storage/async-storage';
import Constants from 'expo-constants';
import { Platform } from 'react-native';
import { sunucuSec } from './adres';

const ADRES = 'sunucu-adresi';
const ANAHTAR = 'api-anahtari';

// mobil/.env dosyasından derlenirken gömülür; dosya yoksa boştur ve bilgisayardaki backend aranır.
export const GOMULU = {
  adres: process.env.EXPO_PUBLIC_SUNUCU_ADRESI || '',
  anahtar: process.env.EXPO_PUBLIC_API_ANAHTARI || '',
};

// Geliştirmede uygulama bilgisayardan yüklendiği için IP'yi oradan alıyoruz; backend aynı bilgisayarda.
function bilgisayarAdresi() {
  const host = (Constants.expoConfig?.hostUri || '').split(':')[0];
  return `http://${host || 'localhost'}:8080`;
}

// Kurulu uygulama (APK) bilgisayarın adresini bilemez; orada yerel yedeğin adresi Ayarlar'a elle yazılır.
export const YEREL_BULUNUR = Platform.OS === 'web' || !!Constants.expoConfig?.hostUri;

// Sunucu: { adres, anahtar }. Anahtar yalnızca sanal sunucuda gerekir, yerelde boştur.
export async function sunucuOku() {
  let kayitli = {};
  try {
    kayitli = { adres: await AsyncStorage.getItem(ADRES), anahtar: await AsyncStorage.getItem(ANAHTAR) };
  } catch {}
  return sunucuSec(kayitli, GOMULU, bilgisayarAdresi());
}

const yaz = (ad, deger) => (deger ? AsyncStorage.setItem(ad, deger) : AsyncStorage.removeItem(ad));

// adres boşsa gömülü sunucu, YEREL ise bilgisayar kullanılır. Bağlanılacak sunucuyu döndürür.
export async function sunucuYaz(kayitli) {
  try {
    await yaz(ADRES, kayitli.adres);
    await yaz(ANAHTAR, kayitli.anahtar);
  } catch {}
  return sunucuSec(kayitli, GOMULU, bilgisayarAdresi());
}

export async function istek({ adres, anahtar }, yol, govde) {
  const kesici = new AbortController();
  const zaman = setTimeout(() => kesici.abort(), 4000);
  try {
    const r = await fetch(`${adres}/api${yol}`, {
      signal: kesici.signal,
      headers: {
        ...(anahtar && { 'X-API-Key': anahtar }),
        ...(govde && { 'Content-Type': 'application/json' }),
      },
      ...(govde && { method: 'POST', body: JSON.stringify(govde) }),
    });
    const veri = await r.json();
    if (!r.ok) {
      const h = new Error(veri.hata || `Sunucu hatası (${r.status})`);
      h.kod = r.status;
      throw h;
    }
    return veri;
  } finally {
    clearTimeout(zaman);
  }
}
