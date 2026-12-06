drop table if exists comments cascade;
drop table if exists post_likes cascade;
drop table if exists posts cascade;
drop table if exists moderdators cascade;
drop table if exists community_members cascade;
drop table if exists communities cascade;
drop table if exists users cascade;

create extension if not exists ltree;

create table users (
    id uuid primary key default  gen_random_uuid(),
    username VARCHAR(50) unique not null, 
    email VARCHAR(255) unique not null,
    password_hash text,
    description varchar(500) not null default '',
    avatar_url text not null default '',
    role varchar(20) not null default 'user' check (role in ('user', 'admin')),
    created_at timestamp with time zone default current_timestamp

);
create table communities (
    id uuid primary key default gen_random_uuid(),
    name varchar(50) not null,
    description varchar(256),
    created_by uuid references users(id) on delete set null,
    invite_code varchar(16) unique
);
create table community_members(
    user_id uuid references users(id) on delete cascade,
    community_id uuid references communities(id) on delete cascade,
    role varchar(20) not null default 'member' check (role in ('owner', 'moderator', 'member')),
    joined_at timestamp with time zone default current_timestamp,
    primary key(user_id, community_id)
);
create table moderators(
    id uuid primary key default gen_random_uuid(),
    user_id uuid references users(id) on delete cascade,
    community_id uuid references communities(id) on delete cascade,
    permissions TEXT[] default '{}',
    assigned_at timestamp with time zone default current_timestamp,
    unique(community_id, user_id)
);

create table posts (
    id uuid primary key default gen_random_uuid(),
    community_id UUID references communities(id) on delete cascade, 
    user_id UUID references users(id) on delete cascade, 
    title varchar(25) not null,
    content text not null,
    media_url text,
    created_at timestamp with time zone default current_timestamp
);

create table comments (
    id uuid primary key default gen_random_uuid(),
    post_id uuid references posts(id) on delete cascade,
    user_id uuid references users(id) on delete cascade, 
    body text not null,
    path ltree not null,
    created_at timestamp with time zone default current_timestamp
);

create table post_likes (
    post_id uuid references posts(id) on delete cascade,
    user_id uuid references users(id) on delete cascade,
    created_at timestamp with time zone default current_timestamp,
    primary key (post_id, user_id)
);

create index comments_path_idx on comments using gist (path);