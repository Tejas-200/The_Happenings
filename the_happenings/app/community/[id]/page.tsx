import PostLayout from "../../components/post";
import PostCard from "../../components/postCard";
import {
  deleteCommunity,
  joinCommunity,
  joinPublicCommunity,
  removeCommunityMember,
  rotateCommunityInviteCode,
  updateCommunityMemberRole,
} from "../../actions";
import { getCommunity, getCommunityMembers, getPosts } from "../../data/api";
import { getAuthToken } from "../../data/auth";

export default async function CommunityPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const token = await getAuthToken();
  const [community, posts] = await Promise.all([
    getCommunity(id, token),
    getPosts(token),
  ]);
  const isSiteAdmin = community.siteRole === "admin";
  const canModerate =
    isSiteAdmin ||
    community.role === "owner" ||
    community.role === "moderator";
  const canManageRoles = isSiteAdmin || community.role === "owner";
  const members =
    canModerate && token ? await getCommunityMembers(id, token) : [];
  const communityPosts = posts.filter((post) => post.communityId === id);

  if (!community.isMember && !isSiteAdmin) {
    return (
      <PostLayout>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h1 className="text-2xl font-bold">{community.name}</h1>
          {isSiteAdmin && (
            <form action={deleteCommunity} className="flex flex-wrap items-center gap-2">
              <input type="hidden" name="communityId" value={community.id} />
              <label htmlFor="delete-community-confirmation" className="sr-only">
                Type DELETE to confirm removing this community
              </label>
              <input
                id="delete-community-confirmation"
                name="confirmation"
                required
                placeholder="Type DELETE to confirm"
                className="rounded border border-gray-300 p-2 text-sm"
              />
              <button
                type="submit"
                className="text-sm font-bold text-red-600 hover:underline"
              >
                Delete community
              </button>
            </form>
          )}
        </div>
        {community.description && <p className="mt-1 text-gray-700">{community.description}</p>}

        <div className="mt-6 rounded-lg border border-gray-300 bg-gray-50 p-5 text-black">
          <p className="font-bold">You aren&apos;t part of this community yet.</p>

          {community.isPrivate ? (
            <form action={joinCommunity} className="mt-4 flex max-w-sm flex-col gap-3">
              <label htmlFor="community-invite-code" className="text-sm font-bold">
                This is a private community. Enter the invite code to join:
              </label>
              <input
                id="community-invite-code"
                name="code"
                required
                maxLength={16}
                placeholder="Enter invite code"
                className="rounded border border-gray-300 bg-white p-2 uppercase"
              />
              <button
                type="submit"
                className="self-start rounded bg-blue-600 px-4 py-2 font-bold text-white hover:bg-blue-700"
              >
                Join with code
              </button>
            </form>
          ) : (
            <form action={joinPublicCommunity} className="mt-4">
              <p className="mb-3 text-sm text-gray-700">
                This is a public community—anyone can join.
              </p>
              <input type="hidden" name="communityId" value={community.id} />
              <button
                type="submit"
                className="rounded bg-blue-600 px-4 py-2 font-bold text-white hover:bg-blue-700"
              >
                Join community
              </button>
            </form>
          )}
        </div>
      </PostLayout>
    );
  }

  return (
    <PostLayout>
      <h1 className="text-2xl font-bold">{community.name}</h1>
      {community.description && <p className="text-gray-700">{community.description}</p>}
      <p className="mt-2 inline-flex rounded-full bg-blue-50 px-3 py-1 text-sm font-bold text-blue-800">
        {isSiteAdmin ? "Site admin" : community.role}
      </p>
      {community.isPrivate && community.inviteCode && (
        <div className="mt-2 flex flex-wrap items-center gap-3 text-sm text-gray-700">
          <p>
            Invite code: <span className="font-mono font-bold">{community.inviteCode}</span>
          </p>
          {canManageRoles && (
            <form action={rotateCommunityInviteCode}>
              <input type="hidden" name="communityId" value={community.id} />
              <button
                type="submit"
                className="font-bold text-blue-700 hover:underline"
              >
                Rotate invite code
              </button>
            </form>
          )}
        </div>
      )}
      {community.isPrivate && !community.inviteCode && canManageRoles && (
        <form action={rotateCommunityInviteCode} className="mt-2">
          <input type="hidden" name="communityId" value={community.id} />
          <button type="submit" className="text-sm font-bold text-blue-700 hover:underline">
            Generate invite code
          </button>
        </form>
      )}
      <div className="mt-4 grid grid-cols-1 gap-6 lg:grid-cols-[minmax(14rem,1fr)_minmax(0,3fr)]">
        {canModerate && (
          <aside className="h-fit rounded-lg border border-gray-200 bg-white p-4">
            <h2 className="mb-3 text-lg font-bold">Community members</h2>
            {members.length === 0 ? (
              <p className="text-sm text-gray-600">No members found.</p>
            ) : (
              <ul className="flex flex-col gap-3">
                {members.map((member) => (
                  <li
                    key={member.userId}
                    className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-gray-200 bg-white p-3"
                  >
                    <div>
                      <span className="font-bold">{member.username}</span>
                      <span className="ml-2 text-sm text-gray-600">{member.role}</span>
                    </div>
                    {member.role !== "owner" && (
                      <div className="flex flex-wrap items-center gap-3">
                        {canManageRoles && (
                          <form
                            action={updateCommunityMemberRole}
                            className="flex items-center gap-2"
                          >
                            <input type="hidden" name="communityId" value={community.id} />
                            <input type="hidden" name="userId" value={member.userId} />
                            <label htmlFor={`role-${member.userId}`} className="sr-only">
                              Role for {member.username}
                            </label>
                            <select
                              id={`role-${member.userId}`}
                              name="role"
                              defaultValue={member.role}
                              className="rounded border border-gray-300 p-1 text-sm"
                            >
                              <option value="member">Member</option>
                              <option value="moderator">Moderator</option>
                            </select>
                            <button
                              type="submit"
                              className="text-sm font-bold text-blue-700 hover:underline"
                            >
                              Save role
                            </button>
                          </form>
                        )}
                        {(canManageRoles || member.role === "member") && (
                          <form action={removeCommunityMember}>
                            <input type="hidden" name="communityId" value={community.id} />
                            <input type="hidden" name="userId" value={member.userId} />
                            <button
                              type="submit"
                              className="text-sm font-bold text-red-600 hover:underline"
                            >
                              Remove
                            </button>
                          </form>
                        )}
                      </div>
                    )}
                  </li>
                ))}
              </ul>
            )}
          </aside>
        )}
        <section className={`min-w-0 ${canModerate ? "" : "lg:col-span-2"}`}>
          <h2 className="mb-3 text-lg font-bold">Posts in this community</h2>
          {communityPosts.length === 0 ? (
            <p className="text-gray-600">No posts yet.</p>
          ) : (
            communityPosts.map((post) => (
              <PostCard
                key={post.id}
                id={post.id}
                title={post.title}
                authorName={post.author}
                communityName={post.community}
                communityId={post.communityId}
                createdAt={post.createdAt}
                canModerate={canModerate}
                mediaUrl={post.mediaUrl}
                comments={post.commentCount}
                likes={post.likeCount}
              />
            ))
          )}
        </section>
      </div>
    </PostLayout>
  );
}