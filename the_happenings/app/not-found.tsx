import Link from "next/link";

export default function NotFound() {
  return (
    <main className="mx-auto mt-10 w-full max-w-2xl px-4 pb-12 text-slate-900">
      <section
        aria-labelledby="not-found-heading"
        className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs"
      >
        <p className="text-xs font-semibold uppercase tracking-wider text-slate-500">
          Not found
        </p>
        <h1
          id="not-found-heading"
          className="mt-1 text-2xl font-semibold tracking-tight text-slate-900"
        >
          We couldn't find that page
        </h1>
        <p className="mt-2 text-sm leading-relaxed text-slate-700">
          The page, post, or community may have been removed, or you may not have access to a private community.
        </p>
        <div className="mt-5 flex flex-wrap items-center gap-3">
          <Link
            href="/"
            className="inline-flex items-center justify-center rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
          >
            Back to home feed
          </Link>
          <Link
            href="/communities"
            className="inline-flex items-center justify-center rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-800 transition hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
          >
            Browse communities
          </Link>
        </div>
      </section>
    </main>
  );
}