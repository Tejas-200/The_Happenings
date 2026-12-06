import PostCard from "./components/postCard";
import PostLayout from "./components/post";
import { getPosts } from "./data/api";
import { getAuthToken } from "./data/auth";

export default async function Home() {
  const token = await getAuthToken();
  const posts = await getPosts(token);

  return (
    <>
      <PostLayout>
        <h2 className="text-2xl font-bold mb-6 text-black">Latest Feed!</h2>
        {posts.map((post) => (
          <PostCard
            key={post.id}
            id={post.id}
            title={post.title}
            authorName={post.author}
            communityName={post.community}
            communityId={post.communityId}
            createdAt={post.createdAt}
            comments={post.commentCount}
            likes={post.likeCount}
          />
        ))}
      </PostLayout>
    </>
  );
}