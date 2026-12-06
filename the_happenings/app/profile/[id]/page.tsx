import Link from "next/link";
import PostLayout from "../../components/post";
import PostCard from "../../components/postCard";
import { getMyCommunities, getPostsByAuthor, getUserProfile } from "../../data/api";
import { Suspense } from "react";
import { getAuthToken } from "../../data/auth";

const API_BASE_URL = (
  process.env.HAPPENINGS_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export default function Profile({ params }: { params: Promise<{ id: string }> }) {
  return (
    <PostLayout>
      <Suspense fallback={<p className="py-4 text-sm text-slate-600">Loading profile...</p>}>
        <ProfileDetails params={params} />
      </Suspense>
    </PostLayout>
  );
}

async function ProfileDetails({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const token = await getAuthToken();
  let isOwnProfile = false;
  if (token) {
    const response = await fetch(`${API_BASE_URL}/api/me`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    if (!response.ok) {
      throw new Error(`Failed to load signed-in profile: ${response.status}`);
    }
    const user: unknown = await response.json();
    if (
      typeof user !== "object" ||
      user === null ||
      !("username" in user) ||
      typeof user.username !== "string"
    ) {
      throw new Error("The profile service returned an invalid user");
    }
    isOwnProfile = user.username === id;
  }

  const [profile, posts] = await Promise.all([
    getUserProfile(id),
    getPostsByAuthor(id, token),
  ]);
  const communities =
    isOwnProfile && token ? await getMyCommunities(token) : [];
  const ownedCommunities = communities.filter((community) => community.role === "owner");
  const moderatedCommunities = communities.filter(
    (community) => community.role === "moderator",
  );

  return (
    <div className="space-y-6">
      <section
        aria-label="User profile"
        className="flex flex-col gap-4 rounded-xl border border-slate-200 bg-white p-6 shadow-xs sm:flex-row sm:items-start sm:justify-between"
      >
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
          {profile.avatarUrl ? (
            <img
              src={profile.avatarUrl}
              alt={`${profile.username}'s avatar`}
              className="h-20 w-20 shrink-0 rounded-full border border-slate-200 object-cover"
            />
          ) : (
            <div
              aria-hidden="true"
              className="flex h-20 w-20 shrink-0 items-center justify-center rounded-full border border-slate-200 bg-slate-100 text-2xl font-semibold text-slate-700"
            >
              {profile.username.charAt(0).toUpperCase()}
            </div>
          )}
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2.5">
              <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
                {profile.username}
              </h1>
              <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700">
                {posts.length} {posts.length === 1 ? "post" : "posts"}
              </span>
            </div>
            <p className="mt-2 whitespace-pre-wrap text-sm leading-relaxed text-slate-700">
              {profile.description || "No profile description yet."}
            </p>
          </div>
        </div>

        {isOwnProfile && (
          <Link
            href={`/profile/${encodeURIComponent(profile.username)}/edit`}
            className="inline-flex shrink-0 items-center justify-center self-start rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-800 transition hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2"
          >
            Edit profile
          </Link>
        )}
      </section>

      {isOwnProfile && (
        <div className="grid gap-6 sm:grid-cols-2">
          <section aria-labelledby="owned-communities-heading" className="space-y-3">
            <h2
              id="owned-communities-heading"
              className="border-b border-slate-200 pb-2 text-lg font-semibold text-slate-900"
            >
              Communities I own
            </h2>
            {ownedCommunities.length > 0 ? (
              <ul className="space-y-2">
                {ownedCommunities.map((community) => (
                  <li key={community.id}>
                    <Link
                      href={`/community/${community.id}`}
                      className="text-blue-700 hover:underline"
                    >
                      {community.name}
                    </Link>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-sm text-slate-600">You don&apos;t own any communities yet.</p>
            )}
          </section>

          <section aria-labelledby="moderated-communities-heading" className="space-y-3">
            <h2
              id="moderated-communities-heading"
              className="border-b border-slate-200 pb-2 text-lg font-semibold text-slate-900"
            >
              Communities I moderate
            </h2>
            {moderatedCommunities.length > 0 ? (
              <ul className="space-y-2">
                {moderatedCommunities.map((community) => (
                  <li key={community.id}>
                    <Link
                      href={`/community/${community.id}`}
                      className="text-blue-700 hover:underline"
                    >
                      {community.name}
                    </Link>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-sm text-slate-600">
                You don&apos;t moderate any communities yet.
              </p>
            )}
          </section>
        </div>
      )}

      <section aria-labelledby="user-posts-heading" className="space-y-4">
        <div className="flex items-center justify-between border-b border-slate-200 pb-2">
          <h2 id="user-posts-heading" className="text-lg font-semibold text-slate-900">
            Posts by {profile.username}
          </h2>
        </div>

        {posts.length > 0 ? (
          <div className="flex flex-col gap-4">
            {posts.map((post) => (
              <PostCard
                key={post.id}
                id={post.id}
                title={post.title}
                authorName={post.author}
                communityName={post.community}
                createdAt={post.createdAt}
                mediaUrl={post.mediaUrl}
                comments={post.commentCount}
                likes={post.likeCount}
              />
            ))}
          </div>
        ) : (
          <p className="rounded-xl border border-slate-200 bg-slate-50 p-5 text-sm text-slate-600">
            No posts found for this user yet.
          </p>
        )}
      </section>
    </div>
  );
}

