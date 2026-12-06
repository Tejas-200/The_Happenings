"use server";

import { redirect } from "next/navigation";
import { revalidatePath } from "next/cache";
import { cookies } from "next/headers";
import { getAuthToken } from "./data/auth";

const API_BASE_URL = (
  process.env.HAPPENINGS_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export async function createPost(formData: FormData) {
  const title = formData.get("title");
  const content = formData.get("content");
  const communityId = formData.get("communityId");
  if (
    typeof title !== "string" ||
    title.trim().length === 0 ||
    title.length > 25 ||
    typeof content !== "string" ||
    content.trim().length === 0 ||
    typeof communityId !== "string" ||
    communityId.length === 0
  ) {
    throw new Error("A title, content, and community are required");
  }

  const token = await getAuthToken();

  if (!token) {
    redirect("/login");
  }

  const mediaField = formData.get("media");
  const file = mediaField instanceof File ? mediaField : null;
  let mediaUrl = "";

  if (file && file.size > 0) {
    const uploadData = new FormData();
    uploadData.append("media", file);

    const uploadRes = await fetch(`${API_BASE_URL}/api/upload/post`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      body: uploadData,
    });

    if (!uploadRes.ok) {
      throw new Error(`Failed to upload media: ${uploadRes.status}`);
    }
    const data = await uploadRes.json();
    mediaUrl = data.url;
  }

  const response = await fetch(`${API_BASE_URL}/api/posts`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({
      title: title.trim(),
      content: content.trim(),
      communityId,
      mediaUrl,
    }),
  });

  if (!response.ok) {
    throw new Error(`Failed to create post: ${response.status}`);
  }
  revalidatePath("/");
  redirect("/");
}

export async function createCommunity(formData: FormData) {
  const name = formData.get("name");
  const description = formData.get("description");
  const isPrivate = formData.get("isPrivate") === "true";

  if (
    typeof name !== "string" ||
    name.trim().length === 0 ||
    name.trim().length > 50 ||
    (description !== null && typeof description !== "string") ||
    (typeof description === "string" && description.length > 256)
  ) {
    throw new Error("A community name is required and must be at most 50 characters");
  }

  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }

  const response = await fetch(`${API_BASE_URL}/api/communities`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({
      name: name.trim(),
      description: typeof description === "string" ? description.trim() : "",
      isPrivate,
    }),
  });
  if (!response.ok) {
    throw new Error(`Failed to create community: ${response.status}`);
  }

  const result: unknown = await response.json();
  const inviteCode =
    typeof result === "object" &&
    result !== null &&
    "inviteCode" in result &&
    typeof result.inviteCode === "string"
      ? result.inviteCode
      : "";

  revalidatePath("/communities");
  revalidatePath("/create");

  if (isPrivate && inviteCode.length > 0) {
    redirect(`/communities?created=${encodeURIComponent(inviteCode)}`);
  }

  redirect("/communities?joined=1");
}

export async function joinCommunity(formData: FormData) {
  const code = formData.get("code");
  if (typeof code !== "string" || code.trim().length === 0) {
    throw new Error("An invite code is required");
  }

  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }

  const response = await fetch(`${API_BASE_URL}/api/communities/join`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ code: code.trim() }),
  });
  if (!response.ok) {
    throw new Error(`Failed to join community: ${response.status}`);
  }

  revalidatePath("/communities");
  revalidatePath("/create");
  redirect("/communities?joined=1");
}

export async function joinPublicCommunity(formData: FormData) {
  const communityId = formData.get("communityId");
  if (typeof communityId !== "string" || communityId.trim().length === 0) {
    throw new Error("A community is required");
  }

  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }

  const response = await fetch(
    `${API_BASE_URL}/api/communities/${encodeURIComponent(communityId.trim())}/join`,
    {
      method: "POST",
      headers: {
        Authorization: `Bearer ${token}`,
      },
    }
  );
  if (!response.ok) {
    throw new Error(`Failed to join community: ${response.status}`);
  }

  revalidatePath(`/community/${communityId.trim()}`);
  revalidatePath("/communities");
  redirect(`/community/${encodeURIComponent(communityId.trim())}`);
}

export async function updateCommunityMemberRole(formData: FormData) {
  const communityId = formData.get("communityId");
  const userId = formData.get("userId");
  const role = formData.get("role");
  if (
    typeof communityId !== "string" ||
    !communityId ||
    typeof userId !== "string" ||
    !userId ||
    (role !== "moderator" && role !== "member")
  ) {
    throw new Error("A community, member, and valid role are required");
  }

  const token = await getAuthToken();
  if (!token) redirect("/login");

  const response = await fetch(
    `${API_BASE_URL}/api/communities/${encodeURIComponent(communityId)}/members/${encodeURIComponent(userId)}/role`,
    {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({ role }),
    },
  );
  if (!response.ok) {
    throw new Error(`Failed to update member role: ${response.status}`);
  }

  revalidatePath(`/community/${communityId}`);
  redirect(`/community/${encodeURIComponent(communityId)}`);
}

export async function removeCommunityMember(formData: FormData) {
  const communityId = formData.get("communityId");
  const userId = formData.get("userId");
  if (
    typeof communityId !== "string" ||
    !communityId ||
    typeof userId !== "string" ||
    !userId
  ) {
    throw new Error("A community and member are required");
  }

  const token = await getAuthToken();
  if (!token) redirect("/login");

  const response = await fetch(
    `${API_BASE_URL}/api/communities/${encodeURIComponent(communityId)}/members/${encodeURIComponent(userId)}`,
    {
      method: "DELETE",
      headers: { Authorization: `Bearer ${token}` },
    },
  );
  if (!response.ok) {
    throw new Error(`Failed to remove member: ${response.status}`);
  }

  revalidatePath(`/community/${communityId}`);
  revalidatePath("/communities");
  redirect(`/community/${encodeURIComponent(communityId)}`);
}

export async function rotateCommunityInviteCode(formData: FormData) {
  const communityId = formData.get("communityId");
  if (typeof communityId !== "string" || !communityId) {
    throw new Error("A community is required");
  }

  const token = await getAuthToken();
  if (!token) redirect("/login");

  const response = await fetch(
    `${API_BASE_URL}/api/communities/${encodeURIComponent(communityId)}/invite-code/rotate`,
    {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    },
  );
  if (!response.ok) {
    throw new Error(`Failed to rotate invite code: ${response.status}`);
  }

  revalidatePath(`/community/${communityId}`);
  redirect(`/community/${encodeURIComponent(communityId)}`);
}

export async function deleteCommunity(formData: FormData) {
  const communityId = formData.get("communityId");
  const confirmation = formData.get("confirmation");
  if (
    typeof communityId !== "string" ||
    !communityId ||
    confirmation !== "DELETE"
  ) {
    throw new Error("Confirm community deletion by typing DELETE");
  }

  const token = await getAuthToken();
  if (!token) redirect("/login");

  const response = await fetch(
    `${API_BASE_URL}/api/communities/${encodeURIComponent(communityId)}`,
    {
      method: "DELETE",
      headers: { Authorization: `Bearer ${token}` },
    },
  );
  if (!response.ok) {
    throw new Error(`Failed to delete community: ${response.status}`);
  }

  revalidatePath("/communities");
  revalidatePath("/");
  redirect("/communities");
}

export async function deletePost(formData: FormData) {
  const postId = formData.get("postId");
  const communityId = formData.get("communityId");
  if (
    typeof postId !== "string" ||
    !postId ||
    typeof communityId !== "string" ||
    !communityId
  ) {
    throw new Error("A post and community are required");
  }

  const token = await getAuthToken();
  if (!token) redirect("/login");

  const response = await fetch(`${API_BASE_URL}/api/posts/${encodeURIComponent(postId)}`, {
    method: "DELETE",
    headers: { Authorization: `Bearer ${token}` },
  });
  if (!response.ok) {
    throw new Error(`Failed to delete post: ${response.status}`);
  }

  revalidatePath("/");
  revalidatePath(`/community/${communityId}`);
  revalidatePath(`/posts/${postId}`);
  redirect(`/community/${encodeURIComponent(communityId)}`);
}

export async function deleteComment(formData: FormData) {
  const commentId = formData.get("commentId");
  const postId = formData.get("postId");
  if (
    typeof commentId !== "string" ||
    !commentId ||
    typeof postId !== "string" ||
    !postId
  ) {
    throw new Error("A comment and post are required");
  }

  const token = await getAuthToken();
  if (!token) redirect("/login");

  const response = await fetch(`${API_BASE_URL}/api/comments/${encodeURIComponent(commentId)}`, {
    method: "DELETE",
    headers: { Authorization: `Bearer ${token}` },
  });
  if (!response.ok) {
    throw new Error(`Failed to delete comment: ${response.status}`);
  }

  revalidatePath(`/posts/${postId}`);
  redirect(`/posts/${encodeURIComponent(postId)}`);
}

export async function updateSiteRole(formData: FormData) {
  const userId = formData.get("userId");
  const role = formData.get("role");
  if (
    typeof userId !== "string" ||
    !userId ||
    (role !== "admin" && role !== "user")
  ) {
    throw new Error("A user and valid site role are required");
  }

  const token = await getAuthToken();
  if (!token) redirect("/login");

  const response = await fetch(
    `${API_BASE_URL}/api/admin/users/${encodeURIComponent(userId)}/role`,
    {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({ role }),
    },
  );
  if (!response.ok) {
    throw new Error(`Failed to update site role: ${response.status}`);
  }

  revalidatePath("/admin");
  revalidatePath("/", "layout");
  redirect("/admin");
}

export async function createComment(formData: FormData) {
  const postId = formData.get("postId");
  const body = formData.get("body");
  const parentCommentId = formData.get("parentCommentId");
  if (
    typeof postId !== "string" ||
    postId.length === 0 ||
    typeof body !== "string" ||
    body.trim().length === 0
  ) {
    throw new Error("A post and comment are required");
  }
  if (parentCommentId !== null && typeof parentCommentId !== "string") {
    throw new Error("Invalid parent comment");
  }

  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }

  const response = await fetch(
    `${API_BASE_URL}/api/posts/${encodeURIComponent(postId)}/comments`,
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        body: body.trim(),
        ...(parentCommentId ? { parentCommentId } : {}),
      }),
    }
  );

  if (!response.ok) {
    throw new Error(`Failed to create comment: ${response.status}`);
  }

  revalidatePath("/");
  revalidatePath(`/posts/${postId}`);
  redirect(`/posts/${encodeURIComponent(postId)}`);
}

export async function togglePostLike(formData: FormData) {
  const postId = formData.get("postId");
  if (typeof postId !== "string" || postId.length === 0) {
    throw new Error("A post is required");
  }

  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }

  const response = await fetch(
    `${API_BASE_URL}/api/posts/${encodeURIComponent(postId)}/likes`,
    {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    }
  );

  if (!response.ok) {
    throw new Error(`Failed to update like: ${response.status}`);
  }

  revalidatePath("/");
  revalidatePath(`/posts/${postId}`);
  redirect(`/posts/${encodeURIComponent(postId)}`);
}

export type ProfileActionState = { error?: string } | null;

export async function updateProfile(
  _prevState: ProfileActionState,
  formData: FormData
): Promise<ProfileActionState> {
  const description = formData.get("description");
  const avatarField = formData.get("avatar");
  if (
    typeof description !== "string" ||
    description.trim().length > 500 ||
    (avatarField !== null && !(avatarField instanceof File))
  ) {
    return {
      error:
        "Description must be at most 500 characters and the avatar must be an image.",
    };
  }

  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }

  let profileUsername: string | null = null;
  try {
    let avatarUrl = "";
    if (avatarField instanceof File && avatarField.size > 0) {
      if (
        !["image/jpeg", "image/png", "image/webp", "image/gif"].includes(
          avatarField.type
        )
      ) {
        return { error: "Choose a JPEG, PNG, WebP, or GIF image." };
      }
      if (avatarField.size > 5 * 1024 * 1024) {
        return { error: "Avatar images must be 5 MB or smaller." };
      }

      const uploadData = new FormData();
      uploadData.append("media", avatarField);
      const uploadResponse = await fetch(`${API_BASE_URL}/api/upload/avatar`, {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
        body: uploadData,
      });
      if (!uploadResponse.ok) {
        return {
          error: `Could not upload avatar: ${await uploadResponse.text()}`,
        };
      }
      const uploadResult: unknown = await uploadResponse.json();
      if (
        typeof uploadResult !== "object" ||
        uploadResult === null ||
        !("url" in uploadResult) ||
        typeof uploadResult.url !== "string"
      ) {
        return { error: "The media service returned an invalid image URL." };
      }
      avatarUrl = uploadResult.url;
    } else {
      const apiResponse = await fetch(`${API_BASE_URL}/api/me`, {
        headers: { Authorization: `Bearer ${token}` },
        cache: "no-store",
      });
      if (!apiResponse.ok) {
        return { error: `Could not load your profile: ${apiResponse.status}` };
      }
      const currentProfile: unknown = await apiResponse.json();
      if (
        typeof currentProfile !== "object" ||
        currentProfile === null ||
        !("avatarUrl" in currentProfile) ||
        typeof currentProfile.avatarUrl !== "string"
      ) {
        return { error: "The profile service returned an invalid response." };
      }
      avatarUrl = currentProfile.avatarUrl;
    }

    const response = await fetch(`${API_BASE_URL}/api/me/profile`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        description: description.trim(),
        avatarUrl,
      }),
    });
    if (!response.ok) {
      return { error: `Could not save your profile: ${response.status}` };
    }

    const updatedProfile: unknown = await response.json();
    if (
      typeof updatedProfile !== "object" ||
      updatedProfile === null ||
      !("username" in updatedProfile) ||
      typeof updatedProfile.username !== "string" ||
      updatedProfile.username.length === 0
    ) {
      return { error: "The profile service returned an invalid response." };
    }

    profileUsername = updatedProfile.username;
    revalidatePath(`/profile/${encodeURIComponent(profileUsername)}`);
  } catch (error) {
    console.error("Profile update failed", error);
    return { error: "Could not update your profile. Please try again." };
  }
  if (!profileUsername) {
    return { error: "The profile service returned an invalid response." };
  }
  redirect(`/profile/${encodeURIComponent(profileUsername)}`);
}

type AuthActionState = { error?: string; message?: string } | null;

export async function loginAction(
  _prevState: AuthActionState,
  formData: FormData
): Promise<AuthActionState> {
  const email = formData.get("email");
  const password = formData.get("password");
  if (typeof email !== "string" || typeof password !== "string") {
    return { error: "Email and password are required." };
  }

  let loginData: { token: string; username: string };
  try {
    const response = await fetch(`${API_BASE_URL}/api/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: email.trim(), password }),
    });
    if (response.status === 401) {
      return { error: "Invalid email or password. Please try again." };
    }
    if (!response.ok) {
      return { error: "Unable to log in right now. Please try again." };
    }
    const result: unknown = await response.json();
    if (
      typeof result !== "object" ||
      result === null ||
      !("token" in result) ||
      typeof result.token !== "string" ||
      !("username" in result) ||
      typeof result.username !== "string"
    ) {
      return { error: "The login service returned an invalid response." };
    }
    loginData = { token: result.token, username: result.username };
  } catch (error) {
    console.error("Login request failed", error);
    return {
      error: "Unable to connect to the login service. Please try again.",
    };
  }

  const cookieStore = await cookies();
  cookieStore.set("token", loginData.token, {
    httpOnly: true,
    secure: process.env.NODE_ENV === "production",
    sameSite: "lax",
    maxAge: 60 * 60 * 24,
    path: "/",
  });
  revalidatePath("/", "layout");
  redirect(`/profile/${encodeURIComponent(loginData.username)}`);
}

export async function logoutAction() {
  const cookieStore = await cookies();
  cookieStore.delete("token");
  revalidatePath("/", "layout");
  redirect("/");
}

export async function registerAction(
  _prevState: AuthActionState,
  formData: FormData
): Promise<AuthActionState> {
  const username = formData.get("username");
  const email = formData.get("email");
  const password = formData.get("password");
  if (
    typeof username !== "string" ||
    username.trim().length === 0 ||
    username.trim().length > 50 ||
    typeof email !== "string" ||
    typeof password !== "string" ||
    password.length < 8
  ) {
    return {
      error:
        "Enter a username (up to 50 characters), valid email, and password with at least 8 characters.",
    };
  }

  try {
    const response = await fetch(`${API_BASE_URL}/api/register`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        username: username.trim(),
        email: email.trim(),
        password,
      }),
    });
    if (!response.ok) {
      return { error: (await response.text()) || "Unable to register." };
    }
  } catch (error) {
    console.error("Registration request failed", error);
    return {
      error: "Unable to connect to the registration service. Please try again.",
    };
  }

  redirect("/login?registered=1");
}
