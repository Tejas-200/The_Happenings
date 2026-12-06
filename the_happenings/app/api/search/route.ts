import { NextRequest } from "next/server";
import { getAuthToken } from "../../data/auth";

const API_BASE_URL = (
  process.env.HAPPENINGS_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export async function GET(request: NextRequest) {
  const token = await getAuthToken();
  const searchURL = new URL(`${API_BASE_URL}/api/search`);
  searchURL.search = request.nextUrl.search;

  const upstreamResponse = await fetch(searchURL, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    cache: "no-store",
  });

  return new Response(upstreamResponse.body, {
    status: upstreamResponse.status,
    headers: {
      "Cache-Control": "no-store",
      "Content-Type":
        upstreamResponse.headers.get("Content-Type") ?? "application/json",
    },
  });
}
