"use client";

import { useEffect } from "react";
import Link from "next/link";

interface ErrorPageProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function GlobalError({ error, reset }: ErrorPageProps) {
  useEffect(() => {
    console.error("Unhandled page error:", error);
  }, [error]);

  return (
    <main className="mx-auto mt-10 w-full max-w-2xl px-4 pb-12 text-slate-900">
      <section
        aria-labelledby="error-heading"
        aria-live="polite"
        className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs"
      >
        <p className="text-xs font-semibold uppercase tracking-wider text-slate-500">
          Something went wrong
        </p>
        <h1
          id="error-heading"
          className="mt-1 text-2xl font-semibold tracking-tight text-slate-900"
        >
          We couldn&apos;t load this view right now
        </h1>
        <p className="mt-2 text-sm leading-relaxed text-slate-700">
          There was a temporary issue loading your data. Your account and content are safe—you can try again or head back to a calm starting point.
        </p>

        <div className="mt-5 flex flex-wrap items-center gap-3">
          <button
            type="button"
            onClick={reset}
            className="inline-flex items-center justify-center rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
          >
            Try again
          </button>
          <Link
            href="/"
            className="inline-flex items-center justify-center rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-800 transition hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
          >
            Go home
          </Link>
        </div>
      </section>
    </main>
  );
}