import { redirect } from "next/navigation";

export interface Post {
  id: string;
  communityId: string;
  author: string;
  community: string;
  title: string;
  content: string;
  createdAt: string | null;
  commentCount: number;
  likeCount: number;
  mediaUrl?: string;
}

export interface PostFeedPage {
  posts: Post[];
  nextCursor: string;
  hasMore: boolean;
}

const API_BASE_URL = (
  process.env.HAPPENINGS_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export function resolveMediaUrl(mediaUrl: string): string {
  if (mediaUrl.startsWith("https://") || mediaUrl.startsWith("http://")) {
    return mediaUrl;
  }
  return `http://localhost:8080${mediaUrl}`;
}

export interface Community {
  id: string;
  name: string;
  description: string;
  isPrivate?: boolean;
  inviteCode?: string;
  isMember?: boolean;
  role?: CommunityRole;
  siteRole?: SiteRole;
}

export type CommunityRole = "owner" | "moderator" | "member";
export type SiteRole = "user" | "admin";

export interface CommunityMember {
  userId: string;
  username: string;
  role: CommunityRole;
}

export interface AdminUser {
  id: string;
  username: string;
  email: string;
  role: SiteRole;
}

export interface CurrentUser {
  id: string;
  username: string;
  email: string;
  description: string;
  avatarUrl: string;
  role: SiteRole;
}

export interface UserProfile {
  username: string;
  description: string;
  avatarUrl: string;
}

export interface SearchComment {
  id: string;
  body: string;
  author: string;
  postId: string;
  postTitle: string;
}

export interface SearchUser {
  username: string;
}

export interface SearchResults {
  posts: Post[];
  comments: SearchComment[];
  users: SearchUser[];
  communities: Community[];
}

export async function getPosts(token: string | null): Promise<Post[]> {
  const response = await fetch(`${API_BASE_URL}/api/posts`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    cache: "no-store",
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch posts: ${response.status}`);
  }

  return response.json();
}

export async function getPostFeedPage(token: string | null): Promise<PostFeedPage> {
  if (!token) {
    return { posts: [], nextCursor: "", hasMore: false };
  }

  const response = await fetch(`${API_BASE_URL}/api/posts/feed`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!response.ok) {
    throw new Error(`Failed to fetch feed: ${response.status}`);
  }
  return response.json();
}

export async function getPublicCommunities(): Promise<Community[]> {
  const response = await fetch(`${API_BASE_URL}/api/communities/public`, {
    cache: "no-store",
  });
  if (!response.ok) {
    throw new Error(`Failed to fetch public communities: ${response.status}`);
  }
  return response.json();
}

export async function getMyCommunities(token: string): Promise<Community[]> {
  const response = await fetch(`${API_BASE_URL}/api/communities/mine`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (response.status === 401 || response.status === 403) {
    redirect("/login");
  }
  if (!response.ok) {
    throw new Error(`Failed to fetch communities: ${response.status}`);
  }
  return response.json();
}

export async function getCommunity(id: string, token?: string | null): Promise<Community> {
  const response = await fetch(
    `${API_BASE_URL}/api/communities/${encodeURIComponent(id)}`,
    {
      headers: token ? { Authorization: `Bearer ${token}` } : undefined,
      cache: "no-store",
    },
  );
  if (!response.ok) {
    throw new Error(`Failed to fetch community: ${response.status}`);
  }
  return response.json();
}

export async function getCommunityMembers(
  id: string,
  token: string,
): Promise<CommunityMember[]> {
  const response = await fetch(
    `${API_BASE_URL}/api/communities/${encodeURIComponent(id)}/members`,
    {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    },
  );
  if (!response.ok) {
    throw new Error(`Failed to fetch community members: ${response.status}`);
  }
  return response.json();
}

export async function getCurrentUser(token: string): Promise<CurrentUser> {
  const response = await fetch(`${API_BASE_URL}/api/me`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!response.ok) {
    throw new Error(`Failed to fetch current user: ${response.status}`);
  }
  return response.json();
}

export async function getAdminUsers(token: string): Promise<AdminUser[]> {
  const response = await fetch(`${API_BASE_URL}/api/admin/users`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!response.ok) {
    throw new Error(`Failed to fetch users: ${response.status}`);
  }
  return response.json();
}

export async function getUserProfile(username: string): Promise<UserProfile> {
  const response = await fetch(
    `${API_BASE_URL}/api/users/${encodeURIComponent(username)}`,
    { cache: "no-store" },
  );
  if (!response.ok) {
    throw new Error(`Failed to fetch user profile: ${response.status}`);
  }
  return response.json();
}

export async function searchAll(query: string): Promise<SearchResults> {
  const response = await fetch(
    `${API_BASE_URL}/api/search?q=${encodeURIComponent(query)}`,
    { cache: "no-store" },
  );
  if (!response.ok) {
    throw new Error(`Search failed: ${response.status}`);
  }
  return response.json();
}

export async function getPost(id: string, token: string | null): Promise<Post> {
  const posts = await getPosts(token);
  const post = posts.find((p) => p.id === id);
  if (!post) {
    throw new Error(`Post with id ${id} not found`);
  }
  return post;
}

export async function getPostsByAuthor(author: string, token: string | null): Promise<Post[]> {
  const posts = await getPosts(token);
  return posts.filter((post) => post.author === author);
}

export interface Comment {
  id: string;
  author: string;
  body: string;
  path: string;
  createdAt: string | null;
}

export interface PostLikeStatus {
  count: number;
  liked: boolean;
}

export async function getPostLikeStatus(
  postId: string,
  token: string,
): Promise<PostLikeStatus> {
  const response = await fetch(`${API_BASE_URL}/api/posts/${encodeURIComponent(postId)}/likes`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });

  if (!response.ok) {
    throw new Error(`Failed to fetch likes: ${response.status}`);
  }

  return response.json();
}

export async function getComments(postId: string, token: string): Promise<Comment[]> {
  const response = await fetch(`${API_BASE_URL}/api/posts/${encodeURIComponent(postId)}/comments`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!response.ok) {
    throw new Error(`Failed to fetch comments: ${response.status}`);
  }

  return response.json();
}