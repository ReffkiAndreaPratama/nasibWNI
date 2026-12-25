import sharp from 'sharp';
import { writeFileSync } from 'node:fs';

// Mark nasibWNI: dua lengkung saling mengapit satu titik (DESIGN.md §2.1)
function svg(size) {
  const pad = Math.round(size * 0.14);
  const inner = size - pad * 2;
  const stroke = Math.max(6, Math.round(size * 0.055));
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 ${size} ${size}">
  <rect width="${size}" height="${size}" rx="${Math.round(size * 0.22)}" fill="#FAF8F5"/>
  <path d="M ${pad + inner * 0.40} ${pad + inner * 0.18}
           C ${pad + inner * 0.12} ${pad + inner * 0.35}, ${pad + inner * 0.12} ${pad + inner * 0.65}, ${pad + inner * 0.40} ${pad + inner * 0.82}"
        fill="none" stroke="#C6363C" stroke-width="${stroke}" stroke-linecap="round"/>
  <path d="M ${pad + inner * 0.60} ${pad + inner * 0.18}
           C ${pad + inner * 0.88} ${pad + inner * 0.35}, ${pad + inner * 0.88} ${pad + inner * 0.65}, ${pad + inner * 0.60} ${pad + inner * 0.82}"
        fill="none" stroke="#C6363C" stroke-width="${stroke}" stroke-linecap="round"/>
  <circle cx="${size / 2}" cy="${size / 2}" r="${Math.round(size * 0.055)}" fill="#17171B"/>
</svg>`;
}

for (const size of [192, 512]) {
  const file = `public/icon-${size}.png`;
  writeFileSync(file, await sharp(Buffer.from(svg(size))).png().toBuffer());
  console.log(`generated ${file}`);
}
