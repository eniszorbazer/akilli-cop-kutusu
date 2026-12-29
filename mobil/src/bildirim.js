import * as Notifications from 'expo-notifications';
import { Platform } from 'react-native';

// Yerel bildirim: Expo Go'da da çalışır, uygulama açıkken üretilir.
// Uygulama kapalıyken bildirim (uzaktan push) için development build gerekir.
const destek = Platform.OS !== 'web';

if (destek) {
  Notifications.setNotificationHandler({
    handleNotification: async () => ({
      shouldShowBanner: true,
      shouldShowList: true,
      shouldPlaySound: true,
      shouldSetBadge: false,
    }),
  });
}

export async function bildirimHazirla() {
  if (!destek) return;
  try {
    if (Platform.OS === 'android') {
      await Notifications.setNotificationChannelAsync('kutu', {
        name: 'Kutu uyarıları',
        importance: Notifications.AndroidImportance.HIGH,
      });
    }
    await Notifications.requestPermissionsAsync();
  } catch (e) {
    console.warn('bildirim izni alınamadı', e);
  }
}

export async function bildir(baslik, metin) {
  if (!destek) return;
  try {
    await Notifications.scheduleNotificationAsync({
      content: { title: baslik, body: metin, sound: true },
      trigger: Platform.OS === 'android' ? { channelId: 'kutu' } : null,
    });
  } catch (e) {
    console.warn('bildirim gönderilemedi', e);
  }
}
