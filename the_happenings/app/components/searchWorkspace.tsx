"use client";

import React, { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import {
  buildSearchQueryString,
  fetchSearchResults,
  SearchEntityType,
  SearchQueryParams,
  SearchResultsPayload,
  SearchSortOption,
} from "../data/searchAPI";
import ActivityDate from "./activityDate";

const EMPTY_RESULTS: SearchResultsPayload = {
  posts: [],
  comments: [],
  users: [],
  communities: [],
};

function parseParamsFromSearchParams(sp: URLSearchParams): SearchQueryParams {
  const rawType = (sp.get("type") ?? "all").toLowerCase();
  const type: SearchEntityType =
    rawType === "posts" ||
    rawType === "comments" ||
    rawType === "users" ||
    rawType === "communities"
      ? rawType
      : "all";

  const rawSort = (sp.get("sort") ?? "").toLowerCase();
  const sort: SearchSortOption =
    rawSort === "new" || rawSort === "top" || rawSort === "discussed" || rawSort === "relevance"
      ? rawSort
      : "relevance";

  const rawMedia = (sp.get("hasMedia") ?? "").toLowerCase();
  const hasMedia: "" | "true" | "false" =
    rawMedia === "true" || rawMedia === "false" ? rawMedia : "";

  const rawTimeframe = (sp.get("timeframe") ?? "").toLowerCase();
  const timeframe: "" | "day" | "week" | "month" | "year" =
    rawTimeframe === "day" ||
    rawTimeframe === "week" ||
    rawTimeframe === "month" ||
    rawTimeframe === "year"
      ? rawTimeframe
      : "";

  return {
    q: sp.get("q") ?? "",
    type,
    communityId: sp.get("communityId") ?? sp.get("community") ?? "",
    author: sp.get("author") ?? "",
    hasMedia,
    timeframe,
    minLikes: sp.get("minLikes") ?? "",
    minComments: sp.get("minComments") ?? "",
    sort,
  };
}

export default function SearchWorkspace() {
  const router = useRouter();
  const searchParams = useSearchParams();

  const urlState = useMemo(
    () => parseParamsFromSearchParams(new URLSearchParams(searchParams.toString())),
    [searchParams]
  );

  const [queryInput, setQueryInput] = useState(urlState.q ?? "");
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [results, setResults] = useState<SearchResultsPayload>(EMPTY_RESULTS);
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [liveAnnouncement, setLiveAnnouncement] = useState("");

  const filterToggleRef = useRef<HTMLButtonElement | null>(null);
  const lastAnnouncedRef = useRef<number>(0);

  useEffect(() => {
    setQueryInput(urlState.q ?? "");
  }, [urlState.q]);

  useEffect(() => {
    if (queryInput === (urlState.q ?? "")) return;
    const timer = setTimeout(() => {
      const next: SearchQueryParams = { ...urlState, q: queryInput };
      const qs = buildSearchQueryString(next);
      const currentQs = searchParams.toString();
      if (qs !== currentQs) {
        router.replace(qs ? `/search?${qs}` : "/search", { scroll: false });
      }
    }, 250);
    return () => clearTimeout(timer);
  }, [queryInput, router, searchParams, urlState]);

  const applyFilterPatch = (patch: Partial<SearchQueryParams>) => {
    const next: SearchQueryParams = {
      ...urlState,
      ...patch,
      q: queryInput,
    };
    const qs = buildSearchQueryString(next);
    const currentQs = searchParams.toString();
    if (qs !== currentQs) {
      router.replace(qs ? `/search?${qs}` : "/search", { scroll: false });
    }
  };

  const resetFilters = () => {
    setQueryInput("");
    if (searchParams.toString() !== "") {
      router.replace("/search", { scroll: false });
    }
  };

  useEffect(() => {
    const controller = new AbortController();
    let active = true;

    const hasAnyCriteria = Boolean(
      (urlState.q && urlState.q.trim()) ||
        urlState.communityId ||
        urlState.author ||
        urlState.hasMedia ||
        urlState.timeframe ||
        urlState.minLikes ||
        urlState.minComments ||
        (urlState.type && urlState.type !== "all")
    );

    if (!hasAnyCriteria) {
      setResults(EMPTY_RESULTS);
      setErrorMsg(null);
      setLoading(false);
      return () => controller.abort();
    }

    setLoading(true);
    setErrorMsg(null);

    fetchSearchResults(urlState, undefined, controller.signal)
      .then((payload) => {
        if (!active) return;
        setResults(payload);
        setLoading(false);

        const total =
          payload.posts.length +
          payload.comments.length +
          payload.users.length +
          payload.communities.length;
        const now = Date.now();
        if (now - lastAnnouncedRef.current > 600) {
          lastAnnouncedRef.current = now;
          const qLabel = urlState.q?.trim() ? ` matching "${urlState.q.trim()}"` : "";
          setLiveAnnouncement(`Showing ${total} result${total === 1 ? "" : "s"}${qLabel}.`);
        }
      })
      .catch((err: unknown) => {
        if (
          !active ||
          controller.signal.aborted ||
          (err instanceof DOMException && err.name === "AbortError") ||
          (err instanceof Error && err.name === "AbortError")
        ) {
          return;
        }
        setErrorMsg("Unable to load search results right now. Your filters are preserved.");
        setLoading(false);
      });

    return () => {
      active = false;
      controller.abort();
    };
  }, [urlState]);

  const totalCount =
    results.posts.length +
    results.comments.length +
    results.users.length +
    results.communities.length;

  return (
    <section className="mx-auto max-w-5xl px-4 py-6 text-gray-900">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-bold">Search &amp; Filter</h1>
        <button
          ref={filterToggleRef}
          type="button"
          aria-expanded={filtersOpen}
          aria-controls="advanced-search-filters"
          onClick={() => setFiltersOpen((prev) => !prev)}
          className="rounded border border-gray-400 bg-white px-3 py-2 text-sm font-medium text-gray-900 hover:bg-gray-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
        >
          {filtersOpen ? "Hide Filters" : "Filters & Sort"}
        </button>
      </div>

      <div className="mb-4 flex flex-col gap-3 sm:flex-row">
        <label htmlFor="search-keyword-input" className="sr-only">
          Search posts, comments, users, or communities
        </label>
        <input
          id="search-keyword-input"
          type="search"
          value={queryInput}
          onChange={(e) => setQueryInput(e.target.value)}
          placeholder="Search posts, comments, users, or communities..."
          className="flex-1 rounded border border-gray-400 bg-white px-3 py-2 text-base text-gray-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
        />

        <label htmlFor="search-type-select" className="sr-only">
          Result type
        </label>
        <select
          id="search-type-select"
          value={urlState.type ?? "all"}
          onChange={(e) => applyFilterPatch({ type: e.target.value as SearchEntityType })}
          className="rounded border border-gray-400 bg-white px-3 py-2 text-sm text-gray-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
        >
          <option value="all">All types</option>
          <option value="posts">Posts</option>
          <option value="comments">Comments</option>
          <option value="users">Users</option>
          <option value="communities">Communities</option>
        </select>

        <label htmlFor="search-sort-select" className="sr-only">
          Sort posts by
        </label>
        <select
          id="search-sort-select"
          value={urlState.sort ?? "relevance"}
          onChange={(e) => applyFilterPatch({ sort: e.target.value as SearchSortOption })}
          className="rounded border border-gray-400 bg-white px-3 py-2 text-sm text-gray-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
        >
          <option value="relevance">Sort: Relevance</option>
          <option value="new">Sort: Newest</option>
          <option value="top">Sort: Most Liked</option>
          <option value="discussed">Sort: Most Discussed</option>
        </select>
      </div>

      {filtersOpen && (
        <fieldset
          id="advanced-search-filters"
          className="mb-6 rounded border border-gray-300 bg-gray-50 p-4"
        >
          <legend className="px-1 text-sm font-semibold text-gray-900">
            Advanced Filters
          </legend>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <div>
              <label htmlFor="filter-community" className="block text-sm font-medium">
                Community ID
              </label>
              <input
                id="filter-community"
                type="text"
                defaultValue={urlState.communityId ?? ""}
                onBlur={(e) => applyFilterPatch({ communityId: e.target.value })}
                placeholder="e.g. community uuid"
                className="mt-1 w-full rounded border border-gray-400 bg-white px-3 py-1.5 text-sm"
              />
            </div>

            <div>
              <label htmlFor="filter-author" className="block text-sm font-medium">
                Author Username
              </label>
              <input
                id="filter-author"
                type="text"
                defaultValue={urlState.author ?? ""}
                onBlur={(e) => applyFilterPatch({ author: e.target.value })}
                placeholder="e.g. tejas"
                className="mt-1 w-full rounded border border-gray-400 bg-white px-3 py-1.5 text-sm"
              />
            </div>

            <div>
              <label htmlFor="filter-timeframe" className="block text-sm font-medium">
                Timeframe
              </label>
              <select
                id="filter-timeframe"
                value={urlState.timeframe ?? ""}
                onChange={(e) =>
                  applyFilterPatch({
                    timeframe: e.target.value as "" | "day" | "week" | "month" | "year",
                  })
                }
                className="mt-1 w-full rounded border border-gray-400 bg-white px-3 py-1.5 text-sm"
              >
                <option value="">Any time</option>
                <option value="day">Past 24 hours</option>
                <option value="week">Past week</option>
                <option value="month">Past month</option>
                <option value="year">Past year</option>
              </select>
            </div>

            <div>
              <label htmlFor="filter-has-media" className="block text-sm font-medium">
                Media Attachment
              </label>
              <select
                id="filter-has-media"
                value={urlState.hasMedia ?? ""}
                onChange={(e) =>
                  applyFilterPatch({
                    hasMedia: e.target.value as "" | "true" | "false",
                  })
                }
                className="mt-1 w-full rounded border border-gray-400 bg-white px-3 py-1.5 text-sm"
              >
                <option value="">Any</option>
                <option value="true">Has media</option>
                <option value="false">Text / link only</option>
              </select>
            </div>

            <div>
              <label htmlFor="filter-min-likes" className="block text-sm font-medium">
                Minimum Likes
              </label>
              <input
                id="filter-min-likes"
                type="number"
                min={0}
                defaultValue={urlState.minLikes ?? ""}
                onBlur={(e) => applyFilterPatch({ minLikes: e.target.value })}
                className="mt-1 w-full rounded border border-gray-400 bg-white px-3 py-1.5 text-sm"
              />
            </div>

            <div>
              <label htmlFor="filter-min-comments" className="block text-sm font-medium">
                Minimum Comments
              </label>
              <input
                id="filter-min-comments"
                type="number"
                min={0}
                defaultValue={urlState.minComments ?? ""}
                onBlur={(e) => applyFilterPatch({ minComments: e.target.value })}
                className="mt-1 w-full rounded border border-gray-400 bg-white px-3 py-1.5 text-sm"
              />
            </div>
          </div>

          <div className="mt-4 flex items-center gap-3">
            <button
              type="button"
              onClick={resetFilters}
              className="rounded border border-gray-400 bg-white px-3 py-1.5 text-sm font-medium hover:bg-gray-100"
            >
              Clear All Filters
            </button>
            <button
              type="button"
              onClick={() => {
                setFiltersOpen(false);
                filterToggleRef.current?.focus();
              }}
              className="rounded bg-blue-700 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-800"
            >
              Done
            </button>
          </div>
        </fieldset>
      )}

      <div aria-live="polite" className="sr-only">
        {liveAnnouncement}
      </div>

      {loading && <p className="text-sm text-gray-700">Searching...</p>}

      {errorMsg && (
        <div role="alert" className="mb-4 rounded border border-red-400 bg-red-50 p-3 text-sm text-red-900">
          {errorMsg}
        </div>
      )}

      {!loading && !errorMsg && totalCount === 0 && (
        <div className="rounded border border-gray-300 bg-white p-6 text-gray-800">
          <p className="font-medium">No matching results found.</p>
          <p className="mt-1 text-sm text-gray-600">
            Your search text and filters are still in place—try broadening a filter or clearing filters.
          </p>
        </div>
      )}

      {results.posts.length > 0 && (
        <section aria-labelledby="results-posts-heading" className="mt-6">
          <h2 id="results-posts-heading" className="mb-3 text-lg font-semibold">
            Posts ({results.posts.length})
          </h2>
          <ul className="space-y-3">
            {results.posts.map((post) => {
              return (
                <li key={post.id} className="rounded border border-gray-200 bg-white p-4">
                  <Link href={`/posts/${post.id}`} className="text-base font-semibold text-blue-700 hover:underline">
                    {post.title}
                  </Link>
                  <p className="mt-1 text-sm text-gray-700">{post.content}</p>
                  <p className="mt-2 text-xs text-gray-600">
                    By {post.author} in{" "}
                    <Link href={`/community/${post.communityId}`} className="underline">
                      {post.community}
                    </Link>{" "}
                    · {post.commentCount} comments · {post.likeCount} likes
                  </p>
                  <ActivityDate
                    value={post.createdAt}
                    className="mt-1 block text-xs text-gray-500"
                  />
                </li>
              );
            })}
          </ul>
        </section>
      )}

      {results.comments.length > 0 && (
        <section aria-labelledby="results-comments-heading" className="mt-6">
          <h2 id="results-comments-heading" className="mb-3 text-lg font-semibold">
            Comments ({results.comments.length})
          </h2>
          <ul className="space-y-2">
            {results.comments.map((comment) => (
              <li key={comment.id} className="rounded border border-gray-200 bg-white p-3">
                <p className="text-sm text-gray-800">{comment.body}</p>
                <p className="mt-1 text-xs text-gray-600">
                  By {comment.author} on{" "}
                  <Link href={`/posts/${comment.postId}`} className="text-blue-700 underline">
                    {comment.postTitle}
                  </Link>
                </p>
              </li>
            ))}
          </ul>
        </section>
      )}

      {results.users.length > 0 && (
        <section aria-labelledby="results-users-heading" className="mt-6">
          <h2 id="results-users-heading" className="mb-3 text-lg font-semibold">
            Users ({results.users.length})
          </h2>
          <ul className="flex flex-wrap gap-2">
            {results.users.map((user) => (
              <li key={user.username}>
                <Link
                  href={`/profile/${encodeURIComponent(user.username)}`}
                  className="inline-block rounded border border-gray-300 bg-white px-3 py-1.5 text-sm text-blue-700 hover:bg-gray-50"
                >
                  {user.username}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      {results.communities.length > 0 && (
        <section aria-labelledby="results-communities-heading" className="mt-6">
          <h2 id="results-communities-heading" className="mb-3 text-lg font-semibold">
            Communities ({results.communities.length})
          </h2>
          <ul className="space-y-2">
            {results.communities.map((community) => (
              <li key={community.id} className="rounded border border-gray-200 bg-white p-3">
                <Link
                  href={`/community/${community.id}`}
                  className="font-semibold text-blue-700 hover:underline"
                >
                  {community.name}
                </Link>
                {community.description && (
                  <p className="mt-1 text-sm text-gray-700">{community.description}</p>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}
    </section>
  );
}
