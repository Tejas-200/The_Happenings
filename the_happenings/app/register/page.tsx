"use client";

import Link from "next/link";
import { useActionState } from "react";
import { registerAction } from "../actions";

export default function RegisterPage() {
  // useActionState gives us the error state, the wrapped action, and a loading state
  const [state, formAction, isPending] = useActionState(registerAction, null);

  return (
    <main className="max-w-md mx-auto p-4 mt-12">
      <div className="bg-white p-8 rounded-lg shadow border border-gray-200">
        <h1 className="text-2xl font-bold mb-6 text-black text-center">Create an Account</h1>
        
        <form action={formAction} className="flex flex-col gap-4">
          {state?.error && (
            <div className="bg-red-50 border border-red-200 text-red-600 p-3 rounded text-sm">
              {state.error}
            </div>
          )}
          {state?.message && (
            <div role="status" className="rounded border border-green-200 bg-green-50 p-3 text-sm text-green-700">
              {state.message}
            </div>
          )}

          <div className="flex flex-col gap-1">
            <label className="text-sm font-bold text-gray-700">Username</label>
            <input 
              type="text" 
              name="username" 
              maxLength={50}
              className="border border-gray-300 rounded p-2 text-black"
              placeholder="johndoe"
              required
            />
          </div>

          <div className="flex flex-col gap-1">
            <label className="text-sm font-bold text-gray-700">Email</label>
            <input 
              type="email" 
              name="email" 
              className="border border-gray-300 rounded p-2 text-black"
              placeholder="you@example.com"
              required
            />
          </div>

          <div className="flex flex-col gap-1">
            <label className="text-sm font-bold text-gray-700">Password</label>
            <input 
              type="password" 
              name="password" 
              className="border border-gray-300 rounded p-2 text-black"
              placeholder="••••••••"
              minLength={8}
              maxLength={72}
              required
            />
          </div>

          <button 
            type="submit" 
            disabled={isPending}
            className="bg-green-600 text-white font-bold py-2 px-4 rounded hover:bg-green-700 mt-2 disabled:opacity-50"
          >
            {isPending ? "Creating account..." : "Register"}
          </button>
        </form>
        
        <p className="text-sm text-center text-gray-600 mt-4">
          Already have an account?{" "}
          <Link href="/login" className="text-blue-500 hover:underline">
            Log in
          </Link>
        </p>
      </div>
    </main>
  );
}