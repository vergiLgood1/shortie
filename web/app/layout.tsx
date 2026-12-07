
import { ThemeProvider } from "@/components/theme-provider";
import { Toaster } from "@/components/ui/sonner";
import { cn } from "@/lib/utils";
import { Analytics } from "@vercel/analytics/next";
import type { Metadata, Viewport } from "next";
import { Google_Sans_Flex, Source_Code_Pro } from "next/font/google";
import "./globals.css";

// Next derives the size-adjusted fallback face from a static metric table that
// has no Google Sans Flex entry, so it throws "Failed to find font override
// values" and emits a family with no fallback at all. Turn the derivation off
// and name the fallback stack the design tokens already document.
const fontSans = Google_Sans_Flex({
  subsets: ["latin"],
  variable: "--font-sans",
  adjustFontFallback: false,
  fallback: ["ui-sans-serif", "sans-serif", "system-ui"],
});

const fontMono = Source_Code_Pro({
  subsets: ["latin"],
  variable: "--font-mono",
});

export const metadata: Metadata = {
  title: "Shortie",
  description: "Short links with click analytics.",
};

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f2efe5" },
    { media: "(prefers-color-scheme: dark)", color: "#171d19" },
  ],
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <html
      lang="en"
      suppressHydrationWarning
      className={cn("antialiased", fontSans.variable, fontMono.variable)}
    >
      <body>
        <ThemeProvider>{children}</ThemeProvider>
        <Toaster />
        <Analytics />
      </body>
    </html>
  )
}
