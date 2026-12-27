#!/usr/bin/env python3
"""Fail a pull request that does not keep the living documentation up to date.

Usage: docs_check.py BASE HEAD. A rule that does not apply is waived in any commit message of the PR
with a line `Docs-Skip: <rule> <reason>`.
"""
import posixpath
import pathlib
import re
import subprocess
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent / "changelog"))
import collect  # noqa: E402

CODE = re.compile(r"\.(go|ts|vue|scss|css|py|sh|sql)$")
TEST = re.compile(r"(_test\.go|\.test\.ts|\.e2e\.ts)$|(^|/)(__tests__|test_[^/]+)(/|$)")
DECIDED = {
    "src/consts/dark_palette.ts",
    "src/consts/__tests__/visual_decisions.test.ts",
    "src/lib/menu_sections.ts",
    "src/lib/assistant_art.ts",
    "deploy/compose.yaml",
} | {f"src/styles/{p}/{f}" for p in ("desktop", "mobile") for f in ("_variable.scss", "base/_genz.scss", "amount-color.scss")}
INFRA = ("deploy/", "docker/", "conf/", "scripts/backup/", "scripts/update/", "scripts/monitor/", "Dockerfile")
NEW_SCREEN = re.compile(r"^src/views/(desktop|mobile)/.*Page\.vue$")
MAX_AGENTS_BYTES = 4096


def is_product_code(path):
    return path.startswith(("src/", "pkg/", "deploy/")) and not path.endswith(".md") and not TEST.search(path)


def check_changes(changes, base_dirs, skips):
    """changes: list of (status, path). Returns a list of (rule, message)."""
    paths = [p for _, p in changes]
    alive = [p for s, p in changes if s != "D"]
    errors = []

    def need(rule, triggered, satisfied, message):
        if triggered and not satisfied and rule not in skips:
            errors.append((rule, f"{message} Triggered by: {', '.join(sorted(triggered)[:5])}"))

    need("changelog", [p for p in paths if is_product_code(p)],
         any(re.match(r"changelog\.d/(?!README).+\.md$", p) for p in alive) or "CHANGELOG.md" in alive,
         "Add changelog.d/<issue>-<slug>.md.")
    need("adr", [p for p in paths if p in DECIDED],
         any(re.match(r"docs/adr/\d{4}-.+\.md$", p) for p in alive),
         "A file that holds a decision changed: record it in docs/adr/.")
    need("architecture", [p for p in paths if p.startswith(INFRA) and not p.endswith(".md") and not TEST.search(p)],
         any(p.startswith("docs/architecture/") for p in alive),
         "Infrastructure changed: update docs/architecture/.")
    need("screen-help", [p for s, p in changes if s == "A" and NEW_SCREEN.match(p)],
         "docs/domain/screen-help.md" in alive,
         "New screen: add its \"i\" text and tour step to docs/domain/screen-help.md.")

    new_dirs = {posixpath.dirname(p) for s, p in changes
                if s == "A" and CODE.search(p) and not TEST.search(p)
                and p.startswith(("src/", "pkg/finance/", "scripts/"))} - base_dirs - {""}
    missing = [d for d in new_dirs
               if not {f"{d}/AGENTS.md", f"{posixpath.dirname(d)}/AGENTS.md"} & set(alive)]
    need("agents", missing, False, "New folder: add its AGENTS.md or describe it in the parent one.")
    return errors


def check_agents(path, data):
    """Format of one AGENTS.md: small, with a 2 to 5 line dated quote block right after the title."""
    errors = []
    if len(data) > MAX_AGENTS_BYTES:
        errors.append(("format", f"{path} has {len(data)} bytes, the limit is {MAX_AGENTS_BYTES}."))
    lines = [line for line in data.decode("utf-8").splitlines() if line.strip()]
    quote = []
    for line in lines[1:]:
        if not line.startswith(">"):
            break
        quote.append(line)
    if not 2 <= len(quote) <= 5 or not any(re.search(r"Updated \d{4}-\d{2}-\d{2}", q) for q in quote):
        errors.append(("format", f"{path} must start with a title and a quote of 2 to 5 lines with 'Updated YYYY-MM-DD'."))
    return errors


def check_releases(changelog, tags, skips):
    """Every published version has its section before a new entry comes in."""
    missing = [t for t in tags if t[1:] not in collect.sections(changelog)]
    if not missing or "release-notes" in skips:
        return []
    return [("release-notes", f"CHANGELOG.md lacks {', '.join(missing)}: run 'git fetch --tags && "
             "python3 scripts/changelog/collect.py' and commit the result in this PR.")]


def git(*args):
    return subprocess.run(["git", *args], check=True, capture_output=True, text=True).stdout


def main(base, head):
    merge_base = git("merge-base", base, head).strip()
    fields = git("diff", "--name-status", "--no-renames", "-z", merge_base, head).split("\0")
    changes = list(zip(fields[0::2], fields[1::2]))
    base_dirs = {posixpath.dirname(p) for p in git("ls-tree", "-r", "--name-only", merge_base).splitlines()}
    messages = git("log", "--format=%B", f"{merge_base}..{head}")
    skips = set(re.findall(r"^Docs-Skip: *([a-z-]+) +\S.*$", messages, re.M))

    errors = check_changes(changes, base_dirs, skips)
    # Only the ones this PR touches: a branch behind main is not blamed for old files.
    for status, path in changes:
        if status != "D" and posixpath.basename(path) == "AGENTS.md":
            data = subprocess.run(["git", "show", f"{head}:{path}"], check=True, capture_output=True).stdout
            errors += check_agents(path, data)

    if any(s != "D" and re.match(r"changelog\.d/(?!README).+\.md$", p) for s, p in changes):
        errors += check_releases(git("show", f"{head}:CHANGELOG.md"), collect.release_tags(".", merged=base), skips)

    for rule, message in errors:
        print(f"::error title=docs: {rule}::{message}")
    if errors:
        print("How to fix: AGENTS.md (root) and docs/AGENTS.md. If a rule does not apply, say why in a commit"
              " message line: 'Docs-Skip: <rule> <reason>' (rules: changelog, release-notes, adr, architecture, screen-help, agents).")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:3]))
