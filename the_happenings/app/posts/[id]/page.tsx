import PostLayout from "@/app/components/post";
import { getPost } from "@/app/data/api";
import Link from "next/link";
import { Suspense } from "react";
import { getComments } from "@/app/data/api";
import CommentCard from "@/app/components/commentCard";
import { createComment, deletePost, togglePostLike } from "@/app/actions";
import { getCommunity, getPostLikeStatus } from "@/app/data/api";
import { resolveMediaUrl } from "@/app/data/api";
import { getAuthToken } from "@/app/data/auth";
import ActivityDate from "@/app/components/activityDate";

export default function PostPage({ params }: { params: Promise<{ id: string }> }) {
  return (
    <PostLayout>
      <Suspense fallback={<p>Loading post...</p>}>
        <PostDetails params={params} />
      </Suspense>
    </PostLayout>
  );
}

async function PostDetails({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const token = await getAuthToken();
  if (!token) {
    return (
      <p className="text-gray-700">
        <Link href="/login" className="text-blue-600 hover:underline">
          Log in
        </Link>{" "}
        to view this post.
      </p>
    );
  }
  const post = await getPost(id, token);
  const [comments, community] = await Promise.all([
    getComments(id, token),
    getCommunity(post.communityId, token),
  ]);
  const canModerate =
    community.siteRole === "admin" ||
    community.role === "owner" ||
    community.role === "moderator";
  const likeStatus = token
    ? await getPostLikeStatus(id, token)
    : { count: post.likeCount, liked: false };

  return (
    <div>
      <h1 className="text-2xl font-bold mb-4">{post.title}</h1>

      <p>
        posted by:{" "}
        <Link
          href={`/profile/${encodeURIComponent(post.author)}`}
          className="text-blue-500 hover:underline"
        >
          {post.author}
        </Link>
      </p>

      <p>
        At{" "}
        <Link
          href={`/community/${post.communityId}`}
          className="text-blue-500 hover:underline"
        >
          {post.community}
        </Link>
      </p>
      <p className="mt-1 text-sm text-gray-500">
        Posted <ActivityDate value={post.createdAt} />
      </p>
      {canModerate && (
        <form action={deletePost} className="mt-3">
          <input type="hidden" name="postId" value={post.id} />
          <input type="hidden" name="communityId" value={post.communityId} />
          <button
            type="submit"
            className="text-sm font-bold text-red-600 hover:underline"
          >
            Delete post
          </button>
        </form>
      )}

      <div className="mt-4 text-gray-800">content: {post.content}</div>
            {post.mediaUrl && (
        <img 
          src={resolveMediaUrl(post.mediaUrl)} 
          alt="Post attachment" 
          className="w-full max-w-xl h-auto rounded-lg mb-6 border border-gray-200 shadow-sm" 
        />
      )}
      <div className="mt-4 flex items-center gap-3">
        <span className="text-sm text-gray-600">Likes ({likeStatus.count})</span>
        {token ? (
          <form action={togglePostLike}>
            <input type="hidden" name="postId" value={id} />
            <button
              type="submit"
              className="rounded bg-blue-600 px-3 py-1 text-sm font-bold text-white hover:bg-blue-700"
            >
              {likeStatus.liked ? "Unlike" : "Like"}
            </button>
          </form>
        ) : (
          <Link href="/login" className="text-sm text-blue-600 hover:underline">
            Log in to like
          </Link>
        )}
      </div>
      <hr className="my-6 border-gray-300" />
      <h2 className = "flex flex-col gap-2">

        Comments ({comments.length})
      </h2>
      <div className = "flex flex-col gap-2">
        {comments.map((comment) => (
            <CommentCard key={comment.id}
              id={comment.id}
              postId={id}
              author = {comment.author}
              body = {comment.body}
              path={comment.path}
              createdAt={comment.createdAt}
              canReply={Boolean(token)}
              canModerate={canModerate}
              />
        ))}
      </div>
      {token ? (
        <form action={createComment} className="mt-4 flex flex-col gap-2">
          <input type="hidden" name="postId" value={id} />
          <label htmlFor="comment-body" className="font-bold">Add a comment</label>
          <textarea
            id="comment-body"
            name="body"
            required
            maxLength={2000}
            className="min-h-24 rounded border border-gray-300 p-2"
            placeholder="Write a comment..."
          />
          <button
            type="submit"
            className="self-start rounded bg-blue-600 px-4 py-2 font-bold text-white hover:bg-blue-700"
          >
            Comment
          </button>
        </form>
      ) : (
        <p className="mt-4">
          <Link href="/login" className="text-blue-600 hover:underline">
            Log in
          </Link>{" "}
          to comment.
        </p>
      )}
    </div>
  );
}