#!/usr/bin/env python3
"""Delete application rows and files from Supabase Storage without dropping tables."""

import argparse
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from urllib.error import HTTPError, URLError
from urllib.parse import quote
from urllib.request import Request, urlopen


ROOT = Path(__file__).resolve().parents[1]
ENV_FILE = ROOT / ".env.local"
APP_TABLES = (
    "comments",
    "post_likes",
    "posts",
    "moderators",
    "community_members",
    "communities",
    "users",
)
PAGE_SIZE = 1000
DELETE_BATCH_SIZE = 100


def read_env_file():
    values = {}
    if not ENV_FILE.exists():
        return values
    for raw_line in ENV_FILE.read_text(encoding="utf-8").splitlines():
        line = raw_line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        name, value = line.split("=", 1)
        values[name.strip()] = value.strip().strip("\"'")
    return values


def config_value(name, file_values, fallback=None):
    return os.environ.get(name) or file_values.get(name) or fallback


def storage_request(url, service_key, method="GET", body=None):
    headers = {
        "apikey": service_key,
        "Authorization": f"Bearer {service_key}",
    }
    data = None
    if body is not None:
        headers["Content-Type"] = "application/json"
        data = json.dumps(body).encode("utf-8")
    request = Request(url, data=data, headers=headers, method=method)
    with urlopen(request, timeout=30) as response:
        content = response.read()
        return json.loads(content) if content else None


def list_bucket_objects(project_url, bucket, service_key):
    base_url = project_url.rstrip("/")
    pending_prefixes = [""]
    visited_prefixes = set()
    files = []

    while pending_prefixes:
        prefix = pending_prefixes.pop()
        if prefix in visited_prefixes:
            continue
        visited_prefixes.add(prefix)
        offset = 0

        while True:
            result = storage_request(
                f"{base_url}/storage/v1/object/list/{quote(bucket, safe='')}",
                service_key,
                method="POST",
                body={
                    "prefix": prefix,
                    "limit": PAGE_SIZE,
                    "offset": offset,
                    "sortBy": {"column": "name", "order": "asc"},
                },
            )
            if not isinstance(result, list):
                raise RuntimeError("Supabase returned an unexpected Storage listing.")

            for entry in result:
                name = entry.get("name")
                if not isinstance(name, str) or not name:
                    continue
                object_path = f"{prefix}/{name}" if prefix else name
                if entry.get("id") is None:
                    pending_prefixes.append(object_path)
                else:
                    files.append(object_path)

            if len(result) < PAGE_SIZE:
                break
            offset += PAGE_SIZE

    return files


def delete_bucket_objects(project_url, bucket, service_key, files):
    base_url = project_url.rstrip("/")
    endpoint = f"{base_url}/storage/v1/object/{quote(bucket, safe='')}"
    for start in range(0, len(files), DELETE_BATCH_SIZE):
        batch = files[start : start + DELETE_BATCH_SIZE]
        storage_request(
            endpoint,
            service_key,
            method="DELETE",
            body={"prefixes": batch},
        )


def truncate_database(file_values):
    if not shutil.which("psql"):
        raise RuntimeError("psql is required. Install the PostgreSQL client and retry.")

    command = ["psql", "-v", "ON_ERROR_STOP=1"]
    database_url = config_value("DATABASE_URL", file_values)
    if database_url:
        command.extend(["--dbname", database_url])
    else:
        command.extend(
            [
                "--host",
                config_value("PGHOST", file_values, "localhost"),
                "--port",
                config_value("PGPORT", file_values, "5433"),
                "--username",
                config_value("PGUSER", file_values, "postgres"),
                "--dbname",
                config_value("PGDATABASE", file_values, "postgres"),
            ]
        )

    env = os.environ.copy()
    password = config_value("PGPASSWORD", file_values) or file_values.get(
        "database_password"
    )
    if password:
        env["PGPASSWORD"] = password

    tables = ", ".join(f'"{name}"' for name in APP_TABLES)
    sql = f"BEGIN;\nTRUNCATE TABLE {tables} RESTART IDENTITY CASCADE;\nCOMMIT;\n"
    subprocess.run(command, input=sql, text=True, env=env, check=True)


def main():
    parser = argparse.ArgumentParser(
        description=(
            "Wipe PostgreSQL application data and all files in the configured "
            "Supabase Storage bucket. This does not drop tables."
        )
    )
    parser.add_argument(
        "--yes",
        action="store_true",
        help="skip the interactive WIPE confirmation",
    )
    args = parser.parse_args()

    file_values = read_env_file()
    project_url = config_value("SUPABASE_URL", file_values) or config_value(
        "NEXT_PUBLIC_SUPABASE_URL", file_values
    )
    service_key = config_value("SUPABASE_SERVICE_ROLE_KEY", file_values)
    bucket = config_value("SUPABASE_STORAGE_BUCKET", file_values, "media")

    if not project_url:
        raise RuntimeError("Set NEXT_PUBLIC_SUPABASE_URL in .env.local or environment.")
    if not service_key:
        raise RuntimeError(
            "Set SUPABASE_SERVICE_ROLE_KEY in .env.local or environment before wiping media."
        )
    if not shutil.which("psql"):
        raise RuntimeError("psql is required. Install the PostgreSQL client and retry.")

    print(f"Inspecting Supabase bucket {bucket!r}...")
    files = list_bucket_objects(project_url, bucket, service_key)
    print(f"Found {len(files)} Storage object(s).")
    print(f"PostgreSQL tables to clear (not drop): {', '.join(APP_TABLES)}")
    print("Storage objects will be deleted first; database rows are cleared only if that succeeds.")

    if not args.yes:
        try:
            confirmation = input("Type WIPE to permanently delete this data: ")
        except EOFError:
            raise RuntimeError("No confirmation received; nothing was deleted.")
        if confirmation != "WIPE":
            print("Confirmation did not match. Nothing was deleted.")
            return 1

    if files:
        delete_bucket_objects(project_url, bucket, service_key, files)
        print(f"Deleted {len(files)} Storage object(s).")
    else:
        print("Storage bucket is already empty.")

    truncate_database(file_values)
    print("PostgreSQL application data cleared. No tables were dropped.")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (HTTPError, URLError, OSError, subprocess.CalledProcessError, RuntimeError) as error:
        print(f"Wipe failed: {error}", file=sys.stderr)
        raise SystemExit(1)
