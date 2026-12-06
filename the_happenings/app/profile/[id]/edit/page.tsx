
import Link from "next/link";
import { Suspense } from "react";
import { redirect } from "next/navigation";
import ProfileEditForm from "../../../components/ProfileEditForm";
import { getUserProfile } from "../../../data/api";
import { getAuthToken } from "../../../data/auth";

const API_BASE_URL = (
  process.env.HAPPENINGS_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export default async function EditProfilePage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  return (
    <Suspense fallback={<p className="mx-auto mt-8 max-w-2xl p-4 text-sm text-slate-600">Loading profile editor...</p>}>
      <EditProfileContent params={params} />
    </Suspense>
  );
}

async function EditProfileContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }

  const response = await fetch(`${API_BASE_URL}/api/me`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!response.ok) {
    throw new Error(`Failed to verify profile owner: ${response.status}`);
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
  if (user.username !== id) {
    redirect(`/profile/${encodeURIComponent(user.username)}`);
  }

  const profile = await getUserProfile(id);
  return (
    <main className="mx-auto mt-8 w-full max-w-2xl space-y-4 px-4 pb-10 text-slate-900">
      <div>
        <Link
          href={`/profile/${encodeURIComponent(profile.username)}`}
          className="text-sm font-medium text-blue-700 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
        >
          &larr; Back to profile
        </Link>
        <h1 className="mt-2 text-2xl font-semibold tracking-tight">Edit your profile</h1>
      </div>
      <div className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs">
        <ProfileEditForm profile={profile} />
      </div>
    </main>
  );
}