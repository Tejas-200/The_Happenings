"use client";

import Link from "next/link";
import { useActionState } from "react";
import { updateProfile } from "../actions";
import type { UserProfile } from "../data/api";

export default function ProfileEditForm({ profile }: { profile: UserProfile }) {
  const [state, formAction, isPending] = useActionState(updateProfile, null);

  return (
    <form
      action={formAction}
      encType="multipart/form-data"
      className="flex flex-col gap-4 rounded-lg border border-gray-200 bg-white p-6 shadow"
    >
      {state?.error && (
        <p role="alert" className="rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700">
          {state.error}
        </p>
      )}

      <div className="flex flex-col gap-2">
        <label htmlFor="profile-description" className="font-bold">
          Description
        </label>
        <textarea
          id="profile-description"
          name="description"
          maxLength={500}
          defaultValue={profile.description}
          className="min-h-32 rounded border border-gray-300 p-2"
          placeholder="Tell people a little about yourself"
        />
        <p className="text-sm text-gray-500">Up to 500 characters.</p>
      </div>

      <div className="flex flex-col gap-2">
        <label htmlFor="profile-avatar" className="font-bold">
          Avatar
        </label>
        {profile.avatarUrl && (
          <img
            src={profile.avatarUrl}
            alt={`${profile.username}'s current avatar`}
            className="h-24 w-24 rounded-full border border-gray-200 object-cover"
          />
        )}
        <input
          id="profile-avatar"
          name="avatar"
          type="file"
          accept="image/jpeg,image/png,image/webp,image/gif"
          className="rounded border border-gray-300 p-2"
        />
        <p className="text-sm text-gray-500">JPEG, PNG, WebP, or GIF; maximum 5 MB.</p>
      </div>

      <div className="flex gap-3">
        <button
          type="submit"
          disabled={isPending}
          className="rounded bg-blue-600 px-4 py-2 font-bold text-white hover:bg-blue-700 disabled:opacity-50"
        >
          {isPending ? "Saving..." : "Save profile"}
        </button>
        <Link
          href={`/profile/${encodeURIComponent(profile.username)}`}
          className="rounded border border-gray-300 px-4 py-2 font-bold text-gray-700 hover:bg-gray-50"
        >
          Cancel
        </Link>
      </div>
    </form>
  );
}
