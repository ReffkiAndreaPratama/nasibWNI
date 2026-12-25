import type { CapacitorConfig } from '@capacitor/cli';

// APK memuat versi Web produksi (HTTPS) — satu codebase, semua fitur identik.
const config: CapacitorConfig = {
  appId: 'id.nasibwni.app',
  appName: 'nasibWNI',
  webDir: 'public', // tidak dipakai untuk memuat saat server.url aktif; cukup ada untuk cap sync
  server: {
    url: process.env.APP_URL ?? 'https://nasibwni.id',
    cleartext: false,
  },
  android: {
    allowMixedContent: false,
    backgroundColor: '#FAF8F5',
  },
  plugins: {
    StatusBar: {
      style: 'LIGHT',
      backgroundColor: '#FAF8F5',
    },
  },
};

export default config;
