import Link from "next/link";
import { resolveMediaUrl } from "../data/api";
import ActivityDate from "./activityDate";
import { deletePost } from "../actions";


interface PostCardProps {
  id: string;
  title: string;
  authorName: string;
  communityName: string;
  communityId?: string;
  canModerate?: boolean;
  comments: number;
  likes: number;
  createdAt?: string | null;
  mediaUrl?: string;
  
}

export default function PostCard({
  id,
  title,
  authorName,
  communityName,
  communityId,
  canModerate = false,
  comments,
  likes,
  createdAt,
  mediaUrl,
}: PostCardProps) {
  return (
    <div className="bg-white p-4 rounded-lg shadow border border-gray-200 w-full">
      <Link href={`/posts/${id}`} className="text-lg font-semibold text-blue-500 hover:underline mb-2 block">
      <span className = "font-bold text-black">{title}</span>
      </Link>

      <div className="flex justify-between items-center mb-2">
        <span className="font-bold text-black">{authorName}</span>
        {communityId ? (
          <Link
            href={`/community/${communityId}`}
            className="text-sm text-gray-500 hover:text-blue-600 hover:underline"
          >
            {communityName}
          </Link>
        ) : (
          <span className="text-sm text-gray-500">{communityName}</span>
        )}
      </div>
      <ActivityDate value={createdAt} className="mb-2 block text-xs text-gray-500" />
      <div className="flex gap-4 text-sm text-gray-500 font-medium">
        <span>Likes ({likes})</span>
        <span>Comments ({comments})</span>
      </div>
      {canModerate && communityId && (
        <form action={deletePost} className="mt-3">
          <input type="hidden" name="postId" value={id} />
          <input type="hidden" name="communityId" value={communityId} />
          <button
            type="submit"
            className="text-sm font-bold text-red-600 hover:underline"
          >
            Delete post
          </button>
        </form>
      )}
      <span>
        {mediaUrl && (
  <img 
    src={resolveMediaUrl(mediaUrl)} 
    alt="Post attachment" 
    className="w-full h-auto rounded-lg mt-2 mb-4 border border-gray-200" 
  />
)}
      </span>
    </div>
  );
}