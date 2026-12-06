import Link from "next/link";
import { createComment, deleteComment } from "../actions";
import ActivityDate from "./activityDate";

interface CommentProps {
  id: string;
  postId: string;
  author: string;
  body: string;
  path: string;
  createdAt: string | null;
  canReply: boolean;
  canModerate?: boolean;
}

export default function CommentCard({
  id,
  postId,
  author,
  body,
  path,
  createdAt,
  canReply,
  canModerate = false,
}: CommentProps) {
  // Count the dots in the path. "1" has 0 dots, "1.1" has 1, "1.1.1" has 2.
  const depth = (path.match(/\./g) || []).length;
  
  // Calculate padding: 0 dots = 0px, 1 dot = 24px, 2 dots = 48px, etc.
  const paddingLeft = depth * 24;
  return (
    <div 
      style={{ paddingLeft: `${paddingLeft}px` }} 
      className="w-full"
    >
      <div className="bg-white p-4 rounded-lg shadow border border-gray-200 mb-2">
        <div className="flex justify-between items-center mb-1">
          <span className="font-bold text-black text-sm">{author}</span>
          <div className="flex items-center gap-3 text-xs text-gray-400">
            <ActivityDate value={createdAt} />
            <span>Path: {path}</span>
          </div>
        </div>
        <p className="text-gray-800 text-sm">{body}</p>
        {canModerate && (
          <form action={deleteComment} className="mt-2">
            <input type="hidden" name="commentId" value={id} />
            <input type="hidden" name="postId" value={postId} />
            <button
              type="submit"
              className="text-xs font-bold text-red-600 hover:underline"
            >
              Delete comment
            </button>
          </form>
        )}
        {canReply ? (
          <details className="mt-3">
            <summary className="cursor-pointer text-sm font-bold text-blue-600 hover:underline">
              Reply
            </summary>
            <form action={createComment} className="mt-2 flex flex-col gap-2">
              <input type="hidden" name="postId" value={postId} />
              <input type="hidden" name="parentCommentId" value={id} />
              <label htmlFor={`reply-${id}`} className="sr-only">
                Reply to {author}
              </label>
              <textarea
                id={`reply-${id}`}
                name="body"
                required
                maxLength={2000}
                className="min-h-20 rounded border border-gray-300 p-2"
                placeholder={`Reply to ${author}...`}
              />
              <button
                type="submit"
                className="self-start rounded bg-blue-600 px-3 py-1 text-sm font-bold text-white hover:bg-blue-700"
              >
                Post reply
              </button>
            </form>
          </details>
        ) : (
          <Link href="/login" className="mt-3 inline-block text-sm text-blue-600 hover:underline">
            Log in to reply
          </Link>
        )}
      </div>
    </div>
  );
}