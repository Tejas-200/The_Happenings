import PostLayout from "./components/post";
import InfinitePostFeed from "./components/infinitePostFeed";
import { getPostFeedPage } from "./data/api";
import { getAuthToken } from "./data/auth";

export default async function Home() {
  const token = await getAuthToken();
  const initialPage = await getPostFeedPage(token);

  return (
    <>
      <PostLayout>
        <h2 className="text-2xl font-bold mb-6 text-black">Latest Feed!</h2>
        <InfinitePostFeed
          key={token ? "authenticated-feed" : "anonymous-feed"}
          initialPage={initialPage}
        />
      </PostLayout>
    </>
  );
}