import Image from "next/image"
import Link from "next/link"

import { BrandMark } from "@/components/brand/mark"

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <main className="relative flex min-h-svh flex-col items-center justify-center overflow-hidden p-6 md:p-10">
      <Image
        src="/village.jpeg"
        alt=""
        fill
        priority
        sizes="100vw"
        className="object-cover object-center"
      />
      {/* Overlay dengan efek glass blur */}
      <div className="absolute inset-0 bg-background/50 backdrop-blur-md backdrop-saturate-150" />

      <div className="relative z-10 flex w-full flex-col items-center gap-6">
        <Link
          href="/"
          className="flex items-center gap-2.5 rounded-md focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          <BrandMark className="size-8" />
          <span className="text-base font-semibold">Shortie</span>
        </Link>
        {children}
      </div>
    </main>
  )
}