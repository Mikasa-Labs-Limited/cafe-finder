import type { Metadata, Viewport } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Nairobi Cafe Finder · Mikasa Labs",
  description: "Find your next favourite cafe in Nairobi.",
};

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: dark)", color: "#010929" },
    { media: "(prefers-color-scheme: light)", color: "#0050e8" },
  ],
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="bg-slate-50 text-ink-950 dark:bg-ink-950 dark:text-slate-100">{children}</body>
    </html>
  );
}
