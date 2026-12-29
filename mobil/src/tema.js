export const R = {
  zemin: '#EEF1EF',
  kart: '#FFFFFF',
  yazi: '#17231D',
  soluk: '#5F6E66',
  cizgi: '#D9E0DC',
  govde: '#2F3B36',
  bos: '#DDE4E0',
  yesil: '#1F9D61',
  sari: '#E0A100',
  kirmizi: '#D13B34',
};

export const seviyeRengi = (yuzde, esik) => (yuzde >= esik ? R.kirmizi : yuzde >= 50 ? R.sari : R.yesil);
