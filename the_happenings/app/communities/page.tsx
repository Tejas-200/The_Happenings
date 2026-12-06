import Link from "next/link";
import { Suspense } from "react";
import { createCommunity, joinCommunity } from "../actions";
import { getMyCommunities, getPublicCommunities } from "../data/api";
import { getAuthToken } from "../data/auth";

interface CommunitiesPageProps {
  searchParams: Promise<{ created?: string; joined?: string }>;
}

export default function CommunitiesPage({ searchParams }: CommunitiesPageProps) {
  return (
    <Suspense
      fallback={
        <p className="mx-auto mt-8 max-w-4xl px-4 text-sm text-slate-600">
          Loading communities...
        </p>
      }
    >
      <CommunitiesPageContent searchParams={searchParams} />
    </Suspense>
  );
}

async function CommunitiesPageContent({ searchParams }: CommunitiesPageProps) {
  const token = await getAuthToken();
  if (!token) {
    return (
      <main className="mx-auto mt-8 w-full max-w-4xl px-4 pb-10 text-slate-900">
        <div className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs">
          <h1 className="text-2xl font-semibold tracking-tight">Communities</h1>
          <p className="mt-2 text-sm text-slate-700">
            Log in to create a community, join with an invite code, or manage your communities.
          </p>
          <Link
            href="/login"
            className="mt-4 inline-flex items-center justify-center rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
          >
            Log in
          </Link>
        </div>
      </main>
    );
  }

  const [communities, publicCommunities, params] = await Promise.all([
    getMyCommunities(token),
    getPublicCommunities(),
    searchParams,
  ]);
  const visiblePublicCommunities = publicCommunities.filter(
    (community) => !community.isPrivate,
  );

  return (
    <main className="mx-auto mt-8 w-full max-w-4xl space-y-8 px-4 pb-12 text-slate-900">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Communities</h1>
        <p className="mt-1 text-sm text-slate-600">
          Browse public communities, join private ones with an invite code, or start your own.
        </p>
      </div>

      {params.created && (
        <div
          role="status"
          aria-live="polite"
          className="rounded-xl border border-emerald-300 bg-emerald-50/80 p-4 text-emerald-950"
        >
          <p className="text-sm font-semibold">
            Private community created. Share this invite code:
          </p>
          <p className="mt-1.5 break-all rounded-md border border-emerald-200 bg-white px-3 py-2 font-mono text-base font-semibold text-slate-900">
            {params.created}
          </p>
        </div>
      )}

      {params.joined && (
        <div
          role="status"
          aria-live="polite"
          className="rounded-xl border border-emerald-300 bg-emerald-50/80 p-4 text-sm font-medium text-emerald-950"
        >
          You joined the community.
        </div>
      )}

      <div className="grid gap-6 md:grid-cols-2">
        <section
          aria-labelledby="create-community-heading"
          className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs"
        >
          <h2 id="create-community-heading" className="text-lg font-semibold text-slate-900">
            Create a community
          </h2>
          <form action={createCommunity} className="mt-4 flex flex-col gap-4">
            <div className="flex flex-col gap-1.5">
              <label htmlFor="community-name" className="text-sm font-medium text-slate-800">
                Name
              </label>
              <input
                id="community-name"
                name="name"
                required
                maxLength={50}
                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                placeholder="Community name"
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <label htmlFor="community-description" className="text-sm font-medium text-slate-800">
                Description
              </label>
              <textarea
                id="community-description"
                name="description"
                maxLength={256}
                className="min-h-24 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                placeholder="What is this community about?"
              />
            </div>

            <fieldset className="flex flex-col gap-2 rounded-lg border border-slate-200 bg-slate-50/70 p-3">
              <legend className="px-1 text-sm font-medium text-slate-800">
                Visibility
              </legend>
              <label className="flex cursor-pointer items-start gap-2.5 text-sm text-slate-800">
                <input
                  type="radio"
                  name="isPrivate"
                  value="false"
                  defaultChecked
                  className="mt-0.5 accent-blue-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                />
                <span>
                  <span className="font-medium">Public</span> — anyone can join directly
                </span>
              </label>
              <label className="flex cursor-pointer items-start gap-2.5 text-sm text-slate-800">
                <input
                  type="radio"
                  name="isPrivate"
                  value="true"
                  className="mt-0.5 accent-blue-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                />
                <span>
                  <span className="font-medium">Private</span> — generates a unique invite code
                </span>
              </label>
            </fieldset>

            <button
              type="submit"
              className="self-start rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
            >
              Create community
            </button>
          </form>
        </section>

        <section
          aria-labelledby="join-by-code-heading"
          className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs"
        >
          <h2 id="join-by-code-heading" className="text-lg font-semibold text-slate-900">
            Join with an invite code
          </h2>
          <p className="mt-1 text-sm text-slate-600">
            Have an invite code for a private community? Enter it below to join.
          </p>
          <form action={joinCommunity} className="mt-4 flex flex-col gap-4">
            <div className="flex flex-col gap-1.5">
              <label htmlFor="invite-code" className="text-sm font-medium text-slate-800">
                Invite code
              </label>
              <input
                id="invite-code"
                name="code"
                required
                maxLength={16}
                className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-sm uppercase text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                placeholder="Enter a community code"
              />
            </div>
            <button
              type="submit"
              className="self-start rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
            >
              Join community
            </button>
          </form>
        </section>
      </div>

      <section aria-labelledby="public-communities-heading" className="space-y-4">
        <div className="border-b border-slate-200 pb-2">
          <h2 id="public-communities-heading" className="text-lg font-semibold text-slate-900">
            Public communities
          </h2>
        </div>
        {visiblePublicCommunities.length === 0 ? (
          <p className="rounded-xl border border-slate-200 bg-slate-50 p-5 text-sm text-slate-600">
            No public communities are available yet.
          </p>
        ) : (
          <ul className="flex flex-col gap-3">
            {visiblePublicCommunities.map((community) => (
              <li
                key={community.id}
                className="rounded-xl border border-slate-200 bg-white p-4 shadow-xs transition hover:border-slate-300"
              >
                <h3 className="text-base font-semibold">
                  <Link
                    href={`/community/${community.id}`}
                    className="text-blue-700 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                  >
                    {community.name}
                  </Link>
                </h3>
                {community.description && (
                  <p className="mt-1 text-sm leading-relaxed text-slate-700">
                    {community.description}
                  </p>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section aria-labelledby="your-communities-heading" className="space-y-4">
        <div className="border-b border-slate-200 pb-2">
          <h2 id="your-communities-heading" className="text-lg font-semibold text-slate-900">
            Your communities
          </h2>
        </div>
        {communities.length === 0 ? (
          <p className="rounded-xl border border-slate-200 bg-slate-50 p-5 text-sm text-slate-600">
            You haven&apos;t joined any communities yet.
          </p>
        ) : (
          <ul className="flex flex-col gap-3">
            {communities.map((community) => {
              const roleLabel =
                community.siteRole === "admin"
                  ? "Site admin"
                  : community.role || null;

              return (
                <li
                  key={community.id}
                  className="rounded-xl border border-slate-200 bg-white p-4 shadow-xs transition hover:border-slate-300"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="text-base font-semibold">
                      <Link
                        href={`/community/${community.id}`}
                        className="text-blue-700 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                      >
                        {community.name}
                      </Link>
                    </h3>
                    {roleLabel && (
                      <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700">
                        {roleLabel}
                      </span>
                    )}
                  </div>
                  {community.description && (
                    <p className="mt-1 text-sm leading-relaxed text-slate-700">
                      {community.description}
                    </p>
                  )}
                  {community.isPrivate && community.inviteCode && (
                    <p className="mt-2 text-sm text-slate-700">
                      Invite code:{" "}
                      <span className="rounded bg-slate-100 px-2 py-0.5 font-mono text-xs font-semibold text-slate-900">
                        {community.inviteCode}
                      </span>
                    </p>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </section>
    </main>
  );
}
