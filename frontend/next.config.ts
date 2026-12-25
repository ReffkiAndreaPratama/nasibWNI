import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  // Profil Ringan: standalone output, tanpa telemetry, header minimal
  output: 'standalone',
  poweredByHeader: false,
  reactStrictMode: true,
  compress: true,
  images: {
    formats: ['image/webp'],
    deviceSizes: [640, 828, 1080],
    imageSizes: [96, 128, 256],
  },
  experimental: {
    optimizePackageImports: ['lucide-react'],
  },
};

export default nextConfig;
