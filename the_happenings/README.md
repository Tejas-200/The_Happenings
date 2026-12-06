This is a [Next.js](https://nextjs.org) project bootstrapped with [`create-next-app`](https://nextjs.org/docs/app/api-reference/cli/create-next-app).

## Getting Started

First, run the development server:

```bash
npm run dev
# or
yarn dev
# or
pnpm dev
# or
bun dev
```

Open [http://localhost:3000](http://localhost:3000) with your browser to see the result.

## Database-backed posts

The feed, profile post lists, and post details load from the Go API at
`http://localhost:8080/api/posts`. Start the backend and its PostgreSQL database
before using those pages. To use a different API host, set `HAPPENINGS_API_URL`
to the backend base URL (for example, `http://localhost:8080`).

The backend creates the `post_likes` table automatically when it starts.
Alternatively, apply `../the_happenings_backend/migrations/001_post_likes.sql`
manually to an existing database. New databases created from
`../the_happenings_backend/schema.sql` include the likes table.

## Communities and search

Signed-in users can create communities or join them with an invite code from
`/communities`. Community creators can share their generated invite code. Posts
can only be created in communities the signed-in user has joined. The backend
adds the community ownership/invite-code fields and post media field at startup;
the same changes can be applied manually with
`../the_happenings_backend/migrations/002_communities_and_post_media.sql`.

The global search box searches posts, comments, usernames, and communities.

The backend also assigns global `user`/`admin` roles and community-level
`owner`/`moderator`/`member` roles. Owners can manage community roles and invite
codes; owners, moderators, and site admins can moderate posts and comments.
Role columns are added at startup or can be applied manually with
`../the_happenings_backend/migrations/005_role_based_permissions.sql`. To
bootstrap the first site admin, run this once in PostgreSQL for the intended
account:

```sql
UPDATE users SET role = 'admin' WHERE email = 'your-email@example.com';
```

Site admins can manage global roles from `/admin`. The last site admin cannot
be demoted.

## PostgreSQL accounts and Supabase image storage

The Go API and PostgreSQL own all application data, including accounts,
password hashes, posts, comments, communities, profile descriptions, and image
URLs. Supabase is only used as object storage for post images and avatars.
Existing Go account registration/login uses bcrypt password hashes and
short-lived signed JWTs.

The frontend `.env.local` needs the Supabase project URL:

```env
NEXT_PUBLIC_SUPABASE_URL=...
JWT_SECRET=...
SUPABASE_SERVICE_ROLE_KEY=...
```

Create a **public** Supabase Storage bucket named `media`. The backend handles
all uploads using the secret `SUPABASE_SERVICE_ROLE_KEY`; never expose that key
with a `NEXT_PUBLIC_` prefix. `JWT_SECRET` must be a private random value at
least 32 characters long. Generate one locally with:

```sh
openssl rand -base64 48
```

In deployment, set the URL in the frontend and all three variables in the
backend environment; only the Supabase URL is public.

When run from the project root or backend directory, the Go backend reads these
values and the project URL from the frontend `.env.local`. For production, set
them directly in the backend environment. The service-role key bypasses Storage
RLS, so the app does not need client upload policies; the bucket must be public
so saved image URLs can be viewed without signing in.

Posts and profiles save the returned public media URL in PostgreSQL. Uploaded
files are limited to JPEG, PNG, WebP, or GIF and 5 MB. The backend applies
profile schema changes at startup; the equivalent manual migration is
`../the_happenings_backend/migrations/004_user_profiles.sql`.

To clear application data while keeping all database tables and schema, run
this from the project root:

```sh
python3 scripts/wipe_data.py
```

The script asks you to type `WIPE`, deletes files from the configured Supabase
Storage bucket, then truncates the application tables in a PostgreSQL
transaction. It requires `psql`, the Supabase project URL, and
`SUPABASE_SERVICE_ROLE_KEY`. It uses `DATABASE_URL` when set; otherwise it uses
`PGHOST`, `PGPORT`, `PGUSER`, and `PGDATABASE` (defaulting to the local backend
database) and reads the existing `database_password` from `.env.local` as the
password. Storage and PostgreSQL cannot share one transaction: if the Storage
deletion succeeds but the database step fails, the tables remain intact but
image objects may already have been deleted. The optional `--yes` flag skips
the confirmation prompt.

Accounts previously created in Supabase Auth cannot bring their Supabase
passwords into this app. They must create a PostgreSQL-backed account; if a
Supabase Auth account already has a matching row in the app database, its email
or username may need to be changed/removed by an administrator before
re-registering. Existing Go/Postgres accounts remain usable if they have a
password hash.

You can start editing the page by modifying `app/page.tsx`. The page auto-updates as you edit the file.

This project uses [`next/font`](https://nextjs.org/docs/app/building-your-application/optimizing/fonts) to automatically optimize and load [Geist](https://vercel.com/font), a new font family for Vercel.

## Learn More

To learn more about Next.js, take a look at the following resources:

- [Next.js Documentation](https://nextjs.org/docs) - learn about Next.js features and API.
- [Learn Next.js](https://nextjs.org/learn) - an interactive Next.js tutorial.

You can check out [the Next.js GitHub repository](https://github.com/vercel/next.js) - your feedback and contributions are welcome!

## Deploy on Vercel

The easiest way to deploy your Next.js app is to use the [Vercel Platform](https://vercel.com/new?utm_medium=default-template&filter=next.js&utm_source=create-next-app&utm_campaign=create-next-app-readme) from the creators of Next.js.

Check out our [Next.js deployment documentation](https://nextjs.org/docs/app/building-your-application/deploying) for more details.
