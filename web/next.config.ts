import type { NextConfig } from "next"

const nextConfig: NextConfig = {
  images: {
    // The footer art is large and detailed, and Next 16 serves quality 75 only
    // unless it is allowlisted. 90 keeps the illustration's gradients and
    // foliage free of double-compression smearing.
    qualities: [75, 90],
    // The footer parallax renders its art at 1.12x the viewport width, so a
    // 1920px screen needs ~2150 source pixels. 2560 sits between the default
    // 2048 (too soft) and 3840 (needlessly heavy) steps.
    deviceSizes: [640, 750, 828, 1080, 1200, 1920, 2048, 2560, 3840],
  },
}

export default nextConfig