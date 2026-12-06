import { updateSiteRole } from "../actions";
import { getAdminUsers, getCurrentUser } from "../data/api";
import { getAuthToken } from "../data/auth";
import Link from "next/link";

export default async function AdminPage() {
  const token = await getAuthToken();
  if (!token) {
    return (
      <main className="mx-auto mt-8 w-full max-w-4xl p-4 text-black">
        <h1 className="mb-4 text-2xl font-bold">Site administration</h1>
        <Link href="/login" className="text-blue-700 hover:underline">
          Log in to continue
        </Link>
      </main>
    );
  }

  const currentUser = await getCurrentUser(token);
  if (currentUser.role !== "admin") {
    return (
      <main className="mx-auto mt-8 w-full max-w-4xl p-4 text-black">
        <h1 className="mb-4 text-2xl font-bold">Site administration</h1>
        <p>You do not have permission to manage site roles.</p>
      </main>
    );
  }

  const users = await getAdminUsers(token);
  return (
    <main className="mx-auto mt-8 w-full max-w-4xl p-4 text-black">
      <h1 className="mb-2 text-2xl font-bold">Site administration</h1>
      <p className="mb-6 text-sm text-gray-600">
        Site admins can manage global access. Keep at least one admin account.
      </p>
      <ul className="flex flex-col gap-3">
        {users.map((user) => (
          <li
            key={user.id}
            className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-gray-200 bg-white p-4 shadow"
          >
            <div>
              <p className="font-bold">{user.username}</p>
              <p className="text-sm text-gray-600">{user.email}</p>
            </div>
            <form action={updateSiteRole} className="flex items-center gap-2">
              <input type="hidden" name="userId" value={user.id} />
              <label htmlFor={`site-role-${user.id}`} className="sr-only">
                Site role for {user.username}
              </label>
              <select
                id={`site-role-${user.id}`}
                name="role"
                defaultValue={user.role}
                className="rounded border border-gray-300 p-2"
              >
                <option value="user">User</option>
                <option value="admin">Admin</option>
              </select>
              <button
                type="submit"
                className="rounded bg-blue-600 px-3 py-2 text-sm font-bold text-white hover:bg-blue-700"
              >
                Save
              </button>
            </form>
          </li>
        ))}
      </ul>
    </main>
  );
}
