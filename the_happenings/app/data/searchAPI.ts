export type SearchEntityType = "all" | "posts" | "comments" | "users" | "communities";
export type SearchSortOption = "relevance" | "new" | "top" | "discussed";

export interface SearchPost {
  id: string;
  communityId: string;
  author: string;
  community: string;
  title: string;
  content: string;
  mediaUrl: string;
  createdAt: string | null;
  commentCount: number;
  likeCount: number;
}

export interface SearchCommentItem {
  id: string;
  body: string;
  author: string;
  postId: string;
  postTitle: string;
}

export interface SearchUserItem {
  username: string;
}

export interface SearchCommunityItem {
  id: string;
  name: string;
  description: string;
}

export interface SearchResultsPayload {
  posts: SearchPost[];
  comments: SearchCommentItem[];
  users: SearchUserItem[];
  communities: SearchCommunityItem[];
}

export interface SearchQueryParams {
  q?: string;
  type?: SearchEntityType;
  communityId?: string;
  author?: string;
  hasMedia?: "" | "true" | "false";
  timeframe?: "" | "day" | "week" | "month" | "year";
  minLikes?: string;
  minComments?: string;
  sort?: SearchSortOption;
}

export function buildSearchQueryString(params: SearchQueryParams): string {
  const sp = new URLSearchParams();
  if (params.q?.trim()) sp.set("q", params.q.trim());
  if (params.type && params.type !== "all") sp.set("type", params.type);
  if (params.communityId?.trim()) sp.set("communityId", params.communityId.trim());
  if (params.author?.trim()) sp.set("author", params.author.trim());
  if (params.hasMedia) sp.set("hasMedia", params.hasMedia);
  if (params.timeframe) sp.set("timeframe", params.timeframe);
  if (params.minLikes?.trim()) sp.set("minLikes", params.minLikes.trim());
  if (params.minComments?.trim()) sp.set("minComments", params.minComments.trim());
  if (params.sort) sp.set("sort", params.sort);
  return sp.toString();
}

export async function fetchSearchResults(
  params: SearchQueryParams,
  baseUrl = "",
  signal?: AbortSignal
): Promise<SearchResultsPayload> {
  const qs = buildSearchQueryString(params);
  const url = `${baseUrl}/api/search${qs ? `?${qs}` : ""}`;
  const res = await fetch(url, { cache: "no-store", signal });
  if (!res.ok) {
    throw new Error(`Search failed with status ${res.status}`);
  }
  const data = (await res.json()) as Partial<SearchResultsPayload>;
  return {
    posts: Array.isArray(data.posts) ? data.posts : [],
    comments: Array.isArray(data.comments) ? data.comments : [],
    users: Array.isArray(data.users) ? data.users : [],
    communities: Array.isArray(data.communities) ? data.communities : [],
  };
}