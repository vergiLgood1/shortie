import type { NextConfig } from "next"

const nextConfig: NextConfig = {
  images: {
    // The footer is a painted, gradient-heavy illustration, and Next's default
    // WebP at quality 75 keeps only ~37% of the fine detail in its sky and
    // cloud gradients, which reads as banding. AVIF at the same nominal
    // quality keeps all of it for ~140KB more bytes, so serve AVIF first and
    // leave WebP as the fallback for older browsers.
    formats: ["image/avif", "image/webp"],
    // Next maps an AVIF request's quality through quality * 50/80, so the
    // default 75 lands on libvips q47 and keeps only half the gradient detail.
    // Allowlisting 90 lets the footer ask for q56 AVIF (192KB, ~85% detail,
    // no banding) instead of falling back to 462KB WebP q90 for the same look.
    qualities: [75, 90],
    // The footer parallax renders its art at 1.12x the viewport width, so a
    // 1920px screen needs ~2150 source pixels. 2560 sits between the default
    // 2048 (too soft) and 3840 (needlessly heavy) steps.
    deviceSizes: [640, 750, 828, 1080, 1200, 1920, 2048, 2560, 3840],
  },
}

export default nextConfig
