#!/usr/bin/env python3
"""Regenerate assets/contributors.svg from GitHub commit authors."""
import base64
import json
import os
import sys
import urllib.error
import urllib.request
from html import escape

API = os.environ.get("GITHUB_API_URL", "https://api.github.com").rstrip("/")
REPO = os.environ.get("GITHUB_REPOSITORY", "icodehq/icode-dive")
TOKEN = os.environ.get("GITHUB_TOKEN", "")
OUTPUT = "assets/contributors.svg"
ITEM_SIZE = 64
GAP = 4
MAX_COLUMNS = 12


def fetch_json(url):
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "icode-dive-contributors",
        "X-GitHub-Api-Version": "2022-11-28",
    }
    if TOKEN:
        headers["Authorization"] = "Bearer " + TOKEN
    req = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.load(resp)


def contributor_logins():
    counts = {}
    order = {}
    page = 1
    while True:
        commits = fetch_json(f"{API}/repos/{REPO}/commits?per_page=100&page={page}")
        if not isinstance(commits, list):
            break
        for commit in commits:
            login = (commit.get("author") or {}).get("login")
            if not login or login.endswith("[bot]"):
                continue
            counts[login] = counts.get(login, 0) + 1
            order.setdefault(login, len(order))
        if len(commits) < 100:
            break
        page += 1
    return sorted(counts, key=lambda login: (-counts[login], order[login]))


def fetch_avatar(login):
    url = f"https://github.com/{login}.png?size={ITEM_SIZE * 2}"
    req = urllib.request.Request(url, headers={"User-Agent": "icode-dive-contributors"})
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            data = resp.read()
            content_type = resp.headers.get_content_type()
    except urllib.error.HTTPError as err:
        if err.code == 404:
            return None
        raise
    encoded = base64.b64encode(data).decode("ascii")
    return f"data:{content_type};base64,{encoded}"


def render_svg(entries):
    logins = [login for login, _ in entries]
    count = len(entries)
    columns = min(MAX_COLUMNS, count)
    rows = (count + columns - 1) // columns
    width = ITEM_SIZE * columns + GAP * (columns - 1)
    height = ITEM_SIZE * rows + GAP * (rows - 1)
    lines = [
        f'<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" '
        f'width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img" '
        f'aria-label="Contributors">',
        f"<!-- contributors: {', '.join(logins)} -->",
    ]
    for index, (login, avatar) in enumerate(entries):
        x = (index % columns) * (ITEM_SIZE + GAP)
        y = (index // columns) * (ITEM_SIZE + GAP)
        fill_id = f"fill{index}"
        lines.extend(
            [
                f'<svg x="{x}" y="{y}" width="{ITEM_SIZE}" height="{ITEM_SIZE}">',
                f"<title>{escape(login)}</title>",
                f'<circle cx="{ITEM_SIZE // 2}" cy="{ITEM_SIZE // 2}" r="{ITEM_SIZE // 2}" '
                f'stroke="#c0c0c0" stroke-width="1" fill="url(#{fill_id})" />',
                "<defs>",
                f'<pattern id="{fill_id}" x="0" y="0" width="{ITEM_SIZE}" height="{ITEM_SIZE}" '
                f'patternUnits="userSpaceOnUse">',
                f'<image x="0" y="0" width="{ITEM_SIZE}" height="{ITEM_SIZE}" '
                f'preserveAspectRatio="xMidYMid slice" xlink:href="{avatar}" />',
                "</pattern>",
                "</defs>",
                "</svg>",
            ]
        )
    lines.append("</svg>")
    return "\n".join(lines) + "\n"


def main():
    logins = contributor_logins()
    entries = []
    for login in logins:
        avatar = fetch_avatar(login)
        if avatar is None:
            print(f"contributors: skipping {login} (avatar not found)", file=sys.stderr)
            continue
        entries.append((login, avatar))
    if not entries:
        print("contributors: no contributors found; keeping existing image", file=sys.stderr)
        return 1
    svg = render_svg(entries)
    os.makedirs(os.path.dirname(OUTPUT), exist_ok=True)
    try:
        with open(OUTPUT, "r", encoding="utf-8") as f:
            current = f.read()
    except FileNotFoundError:
        current = None
    names = ", ".join(login for login, _ in entries)
    if current == svg:
        print(f"contributors: unchanged ({names})")
        return 0
    with open(OUTPUT, "w", encoding="utf-8") as f:
        f.write(svg)
    print(f"contributors: updated {OUTPUT} ({names})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
