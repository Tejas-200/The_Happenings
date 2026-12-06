
import Link from "next/link";
import { logoutAction } from "../actions";
import { getAuthToken } from "../data/auth";

export default async function Navbar() {
  const token = await getAuthToken();

  // If a token exists, verify it with Go
  let user: { username: string; role: string } | null = null;
  if (token) {
    const apiBaseUrl = (
      process.env.HAPPENINGS_API_URL ?? "http://localhost:8080"
    ).replace(/\/$/, "");
    const res = await fetch(`${apiBaseUrl}/api/me`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    if (res.ok) {
      const payload: unknown = await res.json();
      if (
        typeof payload === "object" &&
        payload !== null &&
        "username" in payload &&
        typeof payload.username === "string" &&
        "role" in payload &&
        typeof payload.role === "string"
      ) {
        user = { username: payload.username, role: payload.role };
      }
    }
  }

  return (
    <nav className="p-4 bg-white border-b border-gray-200 flex gap-4 items-center">
      <Link href="/" className="font-bold text-black hover:text-blue-500">
        Home
      </Link>
      <Link href="/communities" className="font-bold text-black hover:text-blue-500">
        Communities
      </Link>

      {user ? (
        <>
          <Link href="/create" className="font-bold text-black hover:text-blue-500">
            Create Post
          </Link>
          <Link
            href={`/profile/${encodeURIComponent(user.username)}`}
            className="font-bold text-blue-600 hover:underline"
          >
            Profile
          </Link>
          {user.role === "admin" && (
            <Link href="/admin" className="font-bold text-black hover:text-blue-500">
              Admin
            </Link>
          )}
          <form action={logoutAction} className="ml-auto">
            <button
              type="submit"
              className="text-sm text-red-500 hover:text-red-700 font-bold"
            >
              Logout
            </button>
          </form>
        </>
      ) : (
        <div className="ml-auto flex gap-4">
          <Link href="/login" className="font-bold text-black hover:text-blue-500">
            Login
          </Link>
          <Link href="/register" className="font-bold text-black hover:text-blue-500">
            Register
          </Link>
        </div>
      )}
    </nav>
  );
}