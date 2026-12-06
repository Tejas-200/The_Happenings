import { createPost } from "../actions";
import { redirect } from "next/navigation";
import Link from "next/link";
import { getMyCommunities } from "../data/api";
import { getAuthToken } from "../data/auth";

export default async function CreatePostPage() {
  const token = await getAuthToken();
  if (!token) {
    redirect("/login");
  }
  const communities = await getMyCommunities(token);

  return (
    <main className="max-w-xl mx-auto p-4 mt-8">
      <h1 className="text-2xl font-bold mb-6 text-black">Create a New Post</h1>

      {communities.length === 0 ? (
        <div className="rounded-lg border border-gray-200 bg-white p-6 text-black">
          <p className="mb-4">Join a community or create one before posting.</p>
          <Link href="/communities" className="font-bold text-blue-600 hover:underline">
            Manage communities
          </Link>
        </div>
      ) : (
      <form action={createPost} encType="multipart/form-data" className="flex flex-col gap-4 bg-white p-6 rounded-lg shadow border border-gray-200">
        <div className="flex flex-col gap-1">
          <label htmlFor="community" className="text-sm font-bold text-gray-700">Community</label>
          <select
            id="community"
            name="communityId"
            required
            defaultValue=""
            className="rounded border border-gray-300 p-2 text-black"
          >
            <option value="" disabled>Select a community</option>
            {communities.map((community) => (
              <option key={community.id} value={community.id}>{community.name}</option>
            ))}
          </select>
        </div>

        <div className="flex flex-col gap-1">
          <label htmlFor="post-title" className="text-sm font-bold text-gray-700">Title</label>
          <input 
            type="text" 
            id="post-title"
            name="title" 
            className="border border-gray-300 rounded p-2 text-black"
            placeholder="Post title (max 25 chars)"
            maxLength={25}
            required
          />
        </div>
        

        <div className="flex flex-col gap-1">
          <label htmlFor="post-content" className="text-sm font-bold text-gray-700">Content</label>
          <textarea 
            id="post-content"
            name="content" 
            className="border border-gray-300 rounded p-2 text-black h-32"
            placeholder="What's happening in your neighbourhood?"
            required
          />
        </div>

        <div className="flex flex-col gap-1">
          <label htmlFor="post-media" className="text-sm font-bold text-gray-700">Upload Image (Optional)</label>
          <input 
            type="file" 
            id="post-media"
            name="media" 
            accept="image/*"
            className="border border-gray-300 rounded p-2 text-black"
          />
        </div>

        <button 
          type="submit" 
          className="bg-blue-600 text-white font-bold py-2 px-4 rounded hover:bg-blue-700"
        >
          Create Post
        </button>
        
      </form>
      )}
    </main>
  );
}