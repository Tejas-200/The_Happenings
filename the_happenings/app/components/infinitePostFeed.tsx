"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import PostCard from "./postCard";
import type { Post, PostFeedPage } from "../data/api";

interface InfinitePostFeedProps {
  initialPage: PostFeedPage;
}

export default function InfinitePostFeed({ initialPage }: InfinitePostFeedProps) {
  const [posts, setPosts] = useState(initialPage.posts);
  const [nextCursor, setNextCursor] = useState(initialPage.nextCursor);
  const [hasMore, setHasMore] = useState(initialPage.hasMore);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const sentinelRef = useRef<HTMLDivElement>(null);
  const loadingRef = useRef(false);

  const loadMore = useCallback(async () => {
    if (!hasMore || !nextCursor || loadingRef.current) {
      return;
    }

    loadingRef.current = true;
    setIsLoading(true);
    setError(null);

    try {
      const response = await fetch(`/api/feed?cursor=${encodeURIComponent(nextCursor)}`, {
        cache: "no-store",
      });
      if (!response.ok) {
        throw new Error(`Feed request failed: ${response.status}`);
      }

      const page: PostFeedPage = await response.json();
      if (
        !Array.isArray(page.posts) ||
        typeof page.nextCursor !== "string" ||
        typeof page.hasMore !== "boolean" ||
        (page.hasMore && (!page.nextCursor || page.posts.length === 0))
      ) {
        throw new Error("Feed response has an invalid page shape");
      }

      setPosts((currentPosts) => {
        const existingIds = new Set(currentPosts.map((post) => post.id));
        const newPosts = page.posts.filter((post) => {
          if (existingIds.has(post.id)) {
            return false;
          }
          existingIds.add(post.id);
          return true;
        });
        return [...currentPosts, ...newPosts];
      });
      setNextCursor(page.nextCursor);
      setHasMore(page.hasMore);
    } catch (loadError) {
      console.error("Failed to load the next feed page", loadError);
      setError("Could not load more posts. Please try again.");
    } finally {
      loadingRef.current = false;
      setIsLoading(false);
    }
  }, [hasMore, nextCursor]);

  const loadMoreRef = useRef(loadMore);
  useEffect(() => {
    loadMoreRef.current = loadMore;
  }, [loadMore]);

  useEffect(() => {
    const sentinel = sentinelRef.current;
    if (!sentinel || !hasMore || error || typeof IntersectionObserver === "undefined") {
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          void loadMoreRef.current();
        }
      },
      { rootMargin: "400px" },
    );
    observer.observe(sentinel);
    return () => observer.disconnect();
  }, [hasMore, error]);

  if (posts.length === 0) {
    return (
      <p className="text-gray-600">
        Your feed is empty.{" "}
        <Link href="/communities" className="font-semibold text-blue-600 hover:underline">
          Join a community
        </Link>{" "}
        to see the latest posts.
      </p>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {posts.map((post: Post) => (
        <PostCard
          key={post.id}
          id={post.id}
          title={post.title}
          authorName={post.author}
          communityName={post.community}
          communityId={post.communityId}
          createdAt={post.createdAt}
          mediaUrl={post.mediaUrl}
          comments={post.commentCount}
          likes={post.likeCount}
        />
      ))}

      {hasMore && <div ref={sentinelRef} aria-hidden="true" className="h-px" />}
      {isLoading && (
        <p role="status" className="py-2 text-center text-sm text-gray-600">
          Loading more posts...
        </p>
      )}
      {error && (
        <div role="alert" className="flex flex-col items-center gap-2 py-2">
          <p className="text-sm text-red-700">{error}</p>
          <button
            type="button"
            onClick={() => void loadMore()}
            className="rounded border border-gray-300 px-3 py-1.5 text-sm font-semibold text-blue-700 hover:bg-gray-50"
          >
            Try again
          </button>
        </div>
      )}
      {hasMore && !error && (
        <button
          type="button"
          onClick={() => void loadMore()}
          disabled={isLoading}
          className="self-center rounded border border-gray-300 px-3 py-1.5 text-sm font-semibold text-blue-700 hover:bg-gray-50 disabled:cursor-wait disabled:opacity-60"
        >
          {isLoading ? "Loading..." : "Load more posts"}
        </button>
      )}
      {!hasMore && (
        <p className="py-2 text-center text-sm text-gray-500">You&apos;re all caught up.</p>
      )}
    </div>
  );
}
