// Çalıştır: node --test "test/*.mjs"
import assert from 'node:assert/strict';
import { test } from 'node:test';
import * as m from '../src/adres.js';

const gomulu = { adres: 'https://cop.ornek.com', anahtar: 'gomulu-anahtar' };
const otomatik = 'http://192.168.1.5:8080';
const sec = (kayitli, g = gomulu) => m.sunucuSec(kayitli, g, otomatik);

test('telefonda kayıt yoksa gömülü adres ve anahtar kullanılır', () => {
  assert.deepEqual(sec({ adres: null, anahtar: null }), gomulu);
});
test('yerel yedek seçiliyse adres her açılışta yeniden bulunur, anahtar gönderilmez', () => {
  assert.deepEqual(sec({ adres: m.YEREL, anahtar: null }), { adres: otomatik, anahtar: '' });
});
test('elle yazılan adres gömülüden önce gelir, gömülü anahtar başka adrese gitmez', () => {
  assert.deepEqual(sec({ adres: 'http://10.0.0.2:8080', anahtar: null }), { adres: 'http://10.0.0.2:8080', anahtar: '' });
  assert.deepEqual(sec({ adres: 'https://baska.com', anahtar: 'k' }), { adres: 'https://baska.com', anahtar: 'k' });
});
test('gömülü ayar yoksa eskisi gibi bilgisayarın adresi bulunur', () => {
  assert.deepEqual(sec({ adres: null, anahtar: null }, { adres: '', anahtar: '' }), { adres: otomatik, anahtar: '' });
  assert.deepEqual(sec({ adres: null, anahtar: 'k' }, { adres: '', anahtar: '' }), { adres: otomatik, anahtar: 'k' });
});
