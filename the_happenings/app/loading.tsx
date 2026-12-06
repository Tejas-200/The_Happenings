
import PostLayout from "./components/post";
import PostCard from "./components/postCard";

export default function Loading() {
  return (
    <div>
    <PostLayout>
            {[...Array(3)].map((_, index) => (
              <PostCard
                key={index}
                id={index.toString()}
                title="Loading..."
                authorName="Loading..."
                communityName="Loading..."
                comments={0}
                likes={0}
              />
            ))}
            </PostLayout>
          </div>
        
  );
}