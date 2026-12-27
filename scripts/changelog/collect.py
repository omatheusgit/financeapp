#!/usr/bin/env python3
"""Split the changelog by release, using the version tags and the entries of changelog.d/.

collect.py         write a section for every tag that has none and delete the released entries
collect.py notes   print what changed since the last tag reachable from HEAD (for the release notes)
"""
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
SECTIONS = ("Added", "Changed", "Fixed")
TAG = re.compile(r"^v(\d+)\.(\d+)\.(\d+)$")
EMPTY_TREE = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
UNRELEASED = ("## [Unreleased]\n\nChanges not published yet are in [changelog.d/](changelog.d/), one file each. "
              "They get a section here after their release.\n")


def git(root, *args):
    return subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True, text=True).stdout


def version_key(tag):
    return tuple(int(n) for n in TAG.match(tag).groups())


def release_tags(root, merged=None):
    args = ["tag", "--list", "v*"] + (["--merged", merged] if merged else [])
    return sorted((t for t in git(root, *args).split() if TAG.match(t)), key=version_key)


def bullets(name, text):
    """(section, line) for every line of an entry file."""
    section = None
    for line in text.splitlines():
        if line.startswith("### "):
            section = line[4:].strip()
            if section not in SECTIONS:
                sys.exit(f"{name}: unknown section '{section}', use one of {', '.join(SECTIONS)}")
        elif line.strip():
            if section is None:
                sys.exit(f"{name}: start with '### Added', '### Changed' or '### Fixed'")
            yield section, line


def changes(root, since, ref):
    """Markdown of the entry lines that are in ref and not in since."""
    since = since or EMPTY_TREE
    found = {name: [] for name in SECTIONS}
    paths = git(root, "diff", "--name-only", "--no-renames", "--diff-filter=AM", since, ref, "--", "changelog.d")
    for path in paths.split():
        if path.endswith("README.md") or not path.endswith(".md"):
            continue
        old = set()
        if git(root, "ls-tree", since, "--", path):
            old = set(bullets(path, git(root, "show", f"{since}:{path}")))
        for section, line in bullets(path, git(root, "show", f"{ref}:{path}")):
            if (section, line) not in old:
                found[section].append(line)
    return "\n".join(f"### {name}\n" + "\n".join(lines) + "\n" for name, lines in found.items() if lines)


def sections(text):
    """Version names that already have a section."""
    return set(re.findall(r"^## \[(\d+\.\d+\.\d+)\]", text, flags=re.M))


def collect(root=ROOT):
    if git(root, "rev-parse", "--is-shallow-repository").strip() == "true":
        sys.exit("shallow clone: run 'git fetch --unshallow --tags' first")
    changelog = root / "CHANGELOG.md"
    text = changelog.read_text(encoding="utf-8")
    head, *blocks = re.split(r"^(?=## \[)", text, flags=re.M)
    releases = [b for b in blocks if not b.startswith("## [Unreleased]")]
    tags = release_tags(root)
    added = []
    for previous, tag in zip([None] + tags, tags):
        if tag[1:] in sections(text):
            continue
        date = git(root, "log", "-1", "--format=%cs", tag).strip()
        body = changes(root, previous, tag) or "No user-visible changes.\n"
        releases.append(f"## [{tag[1:]}] - {date}\n\n{body}")
        added.append(tag)

    releases.sort(key=lambda b: version_key("v" + b[4:b.index("]")]), reverse=True)
    changelog.write_text(head + "\n".join(b.rstrip("\n") + "\n" for b in [UNRELEASED] + releases), encoding="utf-8")

    # An entry that did not change since the last tag is fully released.
    deleted = 0
    if tags:
        for path in sorted((root / "changelog.d").glob("*.md")):
            name = f"changelog.d/{path.name}"
            if path.name != "README.md" and git(root, "ls-tree", tags[-1], "--", name):
                if git(root, "show", f"{tags[-1]}:{name}") == path.read_text(encoding="utf-8"):
                    path.unlink()
                    deleted += 1
    return added, deleted


def notes(root=ROOT):
    tags = release_tags(root, merged="HEAD")
    body = changes(root, tags[-1] if tags else None, "HEAD")
    return f"## O que mudou\n\n{body}" if body else ""


if __name__ == "__main__":
    if sys.argv[1:] == ["notes"]:
        print(notes())
    elif not sys.argv[1:]:
        added, deleted = collect()
        print(f"sections added: {', '.join(added) or 'none'}; released entries removed: {deleted}")
    else:
        sys.exit(__doc__)
