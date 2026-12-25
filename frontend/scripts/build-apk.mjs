import { existsSync, mkdirSync, copyFileSync, readFileSync, writeFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';
import path from 'node:path';

const mode = process.argv[2] === 'release' ? 'release' : 'debug';
const root = process.cwd();
const androidDir = path.join(root, 'android');

function run(command, args, cwd = root) {
  const result = spawnSync(command, args, { cwd, stdio: 'inherit', shell: process.platform === 'win32' });
  if (result.status !== 0) {
    console.error(`Gagal menjalankan: ${command} ${args.join(' ')}`);
    process.exit(result.status ?? 1);
  }
}

const isWin = process.platform === 'win32';
const npx = isWin ? 'npx.cmd' : 'npx';

if (!existsSync(androidDir)) {
  console.info('Platform Android belum ada → npx cap add android');
  run(npx, ['cap', 'add', 'android']);
}

// Salin network security config referensi (cleartext hanya untuk localhost dev)
const xmlTarget = path.join(androidDir, 'app/src/main/res/xml/network_security_config.xml');
mkdirSync(path.dirname(xmlTarget), { recursive: true });
copyFileSync(path.join(root, 'scripts/android/network_security_config.xml'), xmlTarget);

run(npx, ['cap', 'sync', 'android']);

// Perpanjang timeout unduhan Gradle distribution untuk koneksi lambat
const wrapperProps = path.join(androidDir, 'gradle/wrapper/gradle-wrapper.properties');
if (existsSync(wrapperProps)) {
  const content = readFileSync(wrapperProps, 'utf8');
  if (!content.includes('networkTimeout=')) {
    writeFileSync(wrapperProps, `${content.trimEnd()}\nnetworkTimeout=120000\n`);
  }
}

const gradle = isWin ? 'gradlew.bat' : './gradlew';
const task = mode === 'release' ? 'assembleRelease' : 'assembleDebug';
run(gradle, [task, '--no-daemon'], androidDir);

const apk = path.join(
  androidDir,
  'app/build/outputs/apk',
  mode,
  mode === 'release' ? 'app-release-unsigned.apk' : 'app-debug.apk',
);
console.info(`\nAPK ${mode} siap: ${apk}`);
if (mode === 'release') {
  console.info('Tanda tangani dengan keystore release sebelum distribusi (apksigner / jarsigner).');
}
