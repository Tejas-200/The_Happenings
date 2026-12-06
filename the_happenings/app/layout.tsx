import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";
import Link from "next/link";
import Image from "next/image";
import { Suspense } from "react";
import Navbar from "./components/NavBar";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "The Happenings",
  description: "Your local community feed.",
};

export const instant = false;

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html
      lang="en"
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <header className="border-b border-gray-200 bg-white">
          <div className="mx-auto flex w-full max-w-7xl items-center gap-4 p-4">
            <nav
              aria-label="Primary navigation"
              className="flex shrink-0 items-center gap-4"
            >
              <Link href="/" aria-label="The Happenings home">
                <Image
                  src="/logo.png"
                  width={40}
                  height={40}
                  alt="The Happenings"
                />
              </Link>

              <Suspense
                fallback={
                  <span className="p-4 text-sm text-gray-500">
                    Loading navigation...
                  </span>
                }
              >
                <Navbar />
              </Suspense>
            </nav>
            <form action="/search" method="get" className="min-w-0 flex-1">
              <input
                type="search"
                name="q"
                aria-label="Search posts, comments, users, and communities"
                placeholder="Search posts, comments, users, communities..."
                className="w-full rounded border border-black-300 p-2 placeholder:text-black/50"
              />
            </form>
            <h1 className="hidden shrink-0 text-xl font-bold text-black md:block">
              The Happenings
            </h1>
          </div>
        </header>
        {children}
      </body>
    </html>
  );
}
