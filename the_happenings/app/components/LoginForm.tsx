"use client";

import Link from "next/link";
import { useActionState } from "react";
import { loginAction } from "../actions";

export default function LoginForm({
  showRegistrationSuccess,
}: {
  showRegistrationSuccess: boolean;
}) {
  const [state, formAction, isPending] = useActionState(loginAction, null);

  return (
    <main className="mx-auto mt-12 max-w-md p-4">
      <div className="rounded-lg border border-gray-200 bg-white p-8 shadow">
        <h1 className="mb-6 text-center text-2xl font-bold text-black">Welcome Back</h1>

        <form action={formAction} className="flex flex-col gap-4">
          {showRegistrationSuccess && (
            <div role="status" className="rounded border border-green-200 bg-green-50 p-3 text-sm text-green-700">
              Account created. Log in with your email and password.
            </div>
          )}
          {state?.error && (
            <div role="alert" className="rounded border border-red-200 bg-red-50 p-3 text-sm text-red-600">
              {state.error}
            </div>
          )}

          <div className="flex flex-col gap-1">
            <label htmlFor="login-email" className="text-sm font-bold text-gray-700">
              Email
            </label>
            <input
              id="login-email"
              type="email"
              name="email"
              className="rounded border border-gray-300 p-2 text-black"
              placeholder="you@example.com"
              required
            />
          </div>

          <div className="flex flex-col gap-1">
            <label htmlFor="login-password" className="text-sm font-bold text-gray-700">
              Password
            </label>
            <input
              id="login-password"
              type="password"
              name="password"
              className="rounded border border-gray-300 p-2 text-black"
              placeholder="••••••••"
              required
            />
          </div>

          <button
            type="submit"
            disabled={isPending}
            className="mt-2 rounded bg-blue-600 px-4 py-2 font-bold text-white hover:bg-blue-700 disabled:opacity-50"
          >
            {isPending ? "Logging in..." : "Log In"}
          </button>
        </form>

        <p className="mt-4 text-center text-sm text-gray-600">
          Don&apos;t have an account?{" "}
          <Link href="/register" className="text-blue-500 hover:underline">
            Register
          </Link>
        </p>
      </div>
    </main>
  );
}
