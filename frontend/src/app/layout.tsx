import type { Metadata } from "next";
import "@/styles/globals.css";

export const metadata: Metadata = {
  title: "nasibWNI — Tryout SKD CPNS 2026 & Komunitas",
  description:
    "Platform latihan paket 5 soal, simulasi CAT SKD CPNS dengan face proctoring, Daily Drop, dan komunitas pejuang ASN.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="id">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
