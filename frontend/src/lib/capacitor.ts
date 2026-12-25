'use client';

export function isNativeApp(): boolean {
  if (typeof window === 'undefined') return false;
  const cap = (window as unknown as { Capacitor?: { isNativePlatform?: () => boolean } }).Capacitor;
  return Boolean(cap?.isNativePlatform?.());
}

/** Inisialisasi ringan khusus APK; tidak menambah bundle saat di Web */
export async function initMobileShell(onBack?: () => boolean): Promise<void> {
  if (!isNativeApp()) return;
  try {
    const [{ StatusBar, Style }, { App }] = await Promise.all([
      import('@capacitor/status-bar'),
      import('@capacitor/app'),
    ]);
    await StatusBar.setStyle({ style: Style.Light });
    await StatusBar.setBackgroundColor({ color: '#FAF8F5' });
    await App.addListener('backButton', ({ canGoBack }) => {
      if (onBack?.()) return;
      if (!canGoBack) App.exitApp();
      else window.history.back();
    });
  } catch {
    // Plugin belum terpasang saat development web — abaikan
  }
}
