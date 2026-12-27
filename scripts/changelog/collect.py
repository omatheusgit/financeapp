#!/usr/bin/env python3
"""Move the entries of changelog.d/ into the [Unreleased] section of CHANGELOG.md."""
import pathlib
import re
import sys

SECTIONS = ("Added", "Changed", "Fixed")
UNRELEASED = "## [Unreleased]\n"


def collect(root: pathlib.Path) -> int:
    changelog = root / "CHANGELOG.md"
    files = sorted(p for p in (root / "changelog.d").glob("*.md") if p.name != "README.md")
    new = {name: [] for name in SECTIONS}
    for path in files:
        section = None
        for line in path.read_text(encoding="utf-8").splitlines():
            if line.startswith("### "):
                section = line[4:].strip()
                if section not in new:
                    sys.exit(f"{path.name}: unknown section '{section}', use one of {', '.join(SECTIONS)}")
            elif line.strip():
                if section is None:
                    sys.exit(f"{path.name}: start with '### Added', '### Changed' or '### Fixed'")
                new[section].append(line)
    if not files:
        return 0

    head, found, body = changelog.read_text(encoding="utf-8").partition(UNRELEASED)
    if not found:
        sys.exit("CHANGELOG.md has no [Unreleased] section")
    # Releases below [Unreleased] stay as they are.
    body, sep, older = body.partition("\n## [")
    parts = re.split(r"^### (.+)\n", body, flags=re.M)
    current = {name: parts[i + 1].strip().splitlines() for i, name in enumerate(parts) if i % 2}
    order = list(SECTIONS) + [name for name in current if name not in SECTIONS]
    blocks = []
    for name in order:
        lines = new.get(name, []) + current.get(name, [])
        if lines:
            blocks.append(f"### {name}\n" + "\n".join(lines) + "\n")
    result = head + UNRELEASED + "\n" + "\n".join(blocks)
    if sep:
        result += sep + older
    changelog.write_text(result, encoding="utf-8")
    for path in files:
        path.unlink()
    return len(files)


if __name__ == "__main__":
    print(f"{collect(pathlib.Path(__file__).resolve().parents[2])} entries collected")
