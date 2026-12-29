// "expo prebuild" sırasında üretilen Android projesine eklenenler.
const { withAndroidManifest, withAppBuildGradle } = require('expo/config-plugins');

// Kurulu uygulama (APK) şifresiz http'yi varsayılan olarak engeller; yerel yedek http://BILGISAYAR_IP:8080 kullanır.
const yerelHttp = (config) =>
  withAndroidManifest(config, (c) => {
    c.modResults.manifest.application[0].$['android:usesCleartextTraffic'] = 'true';
    return c;
  });

// Varsayılan CMake 3.22 ile gelen ninja, Windows'ta 260 karakteri aşan yollarda derlemeyi durduruyor.
const CMAKE = 'externalNativeBuild { cmake { version "4.1.2" } }';
const uzunYol = (config) =>
  withAppBuildGradle(config, (c) => {
    if (!c.modResults.contents.includes(CMAKE)) c.modResults.contents = c.modResults.contents.replace(/^android \{$/m, `android {\n    ${CMAKE}`);
    return c;
  });

module.exports = (config) => uzunYol(yerelHttp(config));
