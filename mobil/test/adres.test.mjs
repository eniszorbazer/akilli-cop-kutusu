// Çalıştır: node --test "test/*.mjs"
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { adresDuzelt } from '../src/adres.js';

test('alan adı şemasız yazılırsa https olur', () => {
  assert.equal(adresDuzelt('cop.ornek.com'), 'https://cop.ornek.com');
  assert.equal(adresDuzelt('203-0-113-10.sslip.io'), 'https://203-0-113-10.sslip.io');
});
test('yerel IP ve localhost http kalır', () => {
  assert.equal(adresDuzelt('192.168.43.100:8080'), 'http://192.168.43.100:8080');
  assert.equal(adresDuzelt('localhost:8080'), 'http://localhost:8080');
});
test('yazılan şemaya dokunulmaz', () => {
  assert.equal(adresDuzelt('http://cop.ornek.com'), 'http://cop.ornek.com');
  assert.equal(adresDuzelt('https://192.168.1.5'), 'https://192.168.1.5');
});
test('boşluk ve sondaki eğik çizgi temizlenir', () => {
  assert.equal(adresDuzelt('  https://cop.ornek.com//  '), 'https://cop.ornek.com');
});
test('boş giriş boş kalır', () => {
  assert.equal(adresDuzelt('   '), '');
});
