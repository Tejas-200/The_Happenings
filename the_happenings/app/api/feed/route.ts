import { NextRequest, NextResponse } from "next/server";
import { getAuthToken } from "../../data/auth";

const API_BASE_URL = (
  process.env.HAPPENINGS_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export async function GET(request: NextRequest) {
  const token = await getAuthToken();
  if (!token) {
    return NextResponse.json(
      { posts: [], nextCursor: "", hasMore: false },
      { headers: { "Cache-Control": "no-store" } },
    );
  }

  const feedURL = new URL(`${API_BASE_URL}/api/posts/feed`);
  feedURL.search = request.nextUrl.search;
  const upstreamResponse = await fetch(feedURL, {
    headers: { Authorization: `Bearer ${token}` },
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
