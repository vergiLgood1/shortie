"use client"

import Link from "next/link"
import { useEffect, useState } from "react"

import { BrandMark } from "@/components/brand/mark"
import { cn } from "@/lib/utils"

interface SiteHeaderProps {
    focusClass: string
    primaryCtaClass: string
}

export function SiteHeader({ focusClass, primaryCtaClass }: SiteHeaderProps) {
    const [scrolled, setScrolled] = useState(false)

    useEffect(() => {
        const onScroll = () => {
            setScrolled(window.scrollY > 12)
        }

        onScroll()
        window.addEventListener("scroll", onScroll, { passive: true })
        return () => window.removeEventListener("scroll", onScroll)
    }, [])

    return (
        <header
            className={cn(
                "sticky top-0 z-50 transition-[padding] duration-300 ease-out",
                scrolled ? "px-3 pt-3 sm:px-4" : "px-0 pt-0"
            )}
        >
            <div
                className={cn(
                    "mx-auto w-full transition-[max-width,padding,border-radius,background-color,box-shadow] duration-300 ease-out",
                    scrolled
                        ? "max-w-[1201px] rounded-lg bg-[#f2efe5]/95 px-4 shadow-[0_10px_30px_-24px_rgba(43,41,39,0.5)] backdrop-blur sm:px-6"
                        : "max-w-[1440px] rounded-none bg-transparent px-4 shadow-none backdrop-blur-none sm:px-8 lg:px-10"
                )}
            >
                <div className="grid h-[58px] grid-cols-[1fr_auto] items-center gap-4 lg:h-[64px] lg:grid-cols-[1fr_auto_1fr]">
                    <Link
                        href="/"
                        className={cn(
                            "flex items-center gap-2.5 justify-self-start",
                            focusClass
                        )}
                    >
                        <BrandMark className="size-7 sm:size-8" />
                        <span className="landing-display text-[28px] leading-none tracking-[-0.02em] italic sm:text-[30px]">
                            Shortie
                        </span>
                    </Link>

                    <nav
                        aria-label="Sections"
                        className="hidden items-center gap-7 text-[13.5px] text-[#2b2927]/80 lg:flex"
                    >
                        <Link className="transition-colors hover:text-[#2b2927]" href="#links">
                            The links
                        </Link>
                        <Link className="transition-colors hover:text-[#2b2927]" href="#how">
                            How it works
                        </Link>
                        <Link className="transition-colors hover:text-[#2b2927]" href="#faq">
                            FAQ
                        </Link>
                        <Link className="transition-colors hover:text-[#2b2927]" href="/report">
                            Report abuse
                        </Link>
                    </nav>

                    <div className="flex items-center justify-end gap-4 sm:gap-6">
                        <Link
                            href="/login"
                            className={cn(
                                "text-[14px] whitespace-nowrap text-[#2b2927] transition-opacity hover:opacity-70 sm:text-[15px]",
                                focusClass
                            )}
                        >
                            Sign in
                        </Link>
                        <Link href="/signup" className={cn(primaryCtaClass, focusClass)}>
                            Create account
                        </Link>
                    </div>
                </div>
            </div>
        </header>
    )
}