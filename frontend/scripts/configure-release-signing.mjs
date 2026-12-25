import { readFileSync, writeFileSync, existsSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

// Menambahkan signingConfigs.release ke android/app/build.gradle dari environment CI.
// Idempoten: aman dijalankan berulang.
const frontendRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const file = path.join(frontendRoot, 'android/app/build.gradle');
if (!existsSync(file)) throw new Error('android/app/build.gradle tidak ditemukan; jalankan npx cap add android.');

const required = ['MYAPP_RELEASE_STORE_PASSWORD', 'MYAPP_RELEASE_KEY_ALIAS', 'MYAPP_RELEASE_KEY_PASSWORD'];
for (const key of required) {
  if (!process.env[key]) throw new Error(`Environment ${key} wajib untuk build release APK.`);
}

let content = readFileSync(file, 'utf8');
if (content.includes('// nasibWNI-signing')) {
  console.info('Signing config sudah terpasang.');
  process.exit(0);
}

const signingBlock = `    // nasibWNI-signing
    signingConfigs {
        release {
            storeFile file("../keystore.jks")
            storePassword System.getenv("MYAPP_RELEASE_STORE_PASSWORD")
            keyAlias System.getenv("MYAPP_RELEASE_KEY_ALIAS")
            keyPassword System.getenv("MYAPP_RELEASE_KEY_PASSWORD")
        }
    }
`;

if (!content.includes('    buildTypes {')) throw new Error('Blok buildTypes tidak ditemukan di build.gradle.');
content = content.replace('    buildTypes {', `${signingBlock}    buildTypes {`);
content = content.replace(
  /(\s*release\s*\{\s*\n)/,
  '$1            signingConfig signingConfigs.release\n',
);

writeFileSync(file, content);
console.info('Signing config release berhasil dipasang.');
