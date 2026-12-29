// Ayarlar'a yazılan sunucu adresini tamamlar. Yerel IP http, alan adı https sayılır:
// API anahtarı internete şifresiz çıkmasın.
export function adresDuzelt(yazilan) {
  const a = yazilan.trim().replace(/\/+$/, '');
  if (!a || /^https?:\/\//.test(a)) return a;
  return (/^(\d+(\.\d+){3}|localhost)(:|$)/.test(a) ? 'http://' : 'https://') + a;
}

// "Yerel yedek" seçilince adres yerine bu yazılır: bilgisayarın IP'si ağ değişince değişir, her açılışta yeniden bulunur.
export const YEREL = 'yerel';

// Hangi sunucuya bağlanılacağı. Önce telefonda seçilen, yoksa uygulamaya gömülü olan, o da yoksa bilgisayar.
// Gömülü anahtar yalnızca gömülü adrese gönderilir.
export function sunucuSec(kayitli, gomulu, otomatik) {
  const anahtar = kayitli.anahtar || '';
  if (kayitli.adres === YEREL) return { adres: otomatik, anahtar };
  if (kayitli.adres) return { adres: kayitli.adres, anahtar };
  return gomulu.adres ? gomulu : { adres: otomatik, anahtar };
}
