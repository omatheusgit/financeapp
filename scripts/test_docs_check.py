import unittest

from docs_check import check_agents, check_changes, check_releases


def rules(changes, base_dirs=frozenset({"src/lib", "src/views/desktop", "pkg/finance/bills", "deploy"}), skips=frozenset()):
    return sorted(rule for rule, _ in check_changes(changes, set(base_dirs), set(skips)))


class CheckChanges(unittest.TestCase):
    def test_cases(self):
        entry = ("A", "changelog.d/1-x.md")
        cases = [
            ([("M", "src/lib/a.ts")], ["changelog"]),
            ([("M", "src/lib/a.ts"), entry], []),
            ([("M", "src/lib/a.ts"), ("A", "changelog.d/README.md")], ["changelog"]),
            ([("M", "pkg/finance/bills/a_test.go"), ("M", "e2e/desktop/a.e2e.ts")], []),
            ([("M", "src/consts/dark_palette.ts"), entry], ["adr"]),
            ([("M", "src/consts/dark_palette.ts"), entry, ("A", "docs/adr/0020-x.md")], []),
            ([("M", "deploy/compose.yaml"), entry], ["adr", "architecture"]),
            ([("A", "src/views/desktop/NewPage.vue"), entry], ["screen-help"]),
            ([("A", "pkg/finance/new/service.go"), entry], ["agents"]),
            ([("A", "pkg/finance/new/service.go"), entry, ("M", "pkg/finance/AGENTS.md")], []),
        ]
        for changes, expected in cases:
            with self.subTest(changes=changes):
                self.assertEqual(rules(changes), expected)

    def test_skip_waives_only_its_rule(self):
        self.assertEqual(rules([("M", "deploy/compose.yaml")], skips={"adr"}), ["architecture", "changelog"])


class CheckAgents(unittest.TestCase):
    def test_format(self):
        good = b"# x\n\n> What it is.\n> Updated 2026-12-27\n\n- rule\n"
        self.assertEqual(check_agents("a/AGENTS.md", good), [])
        self.assertTrue(check_agents("a/AGENTS.md", b"# x\n\n- rule\n"))
        self.assertTrue(check_agents("a/AGENTS.md", good + b"x" * 4096))

    def test_published_version_without_section(self):
        log = "## [Unreleased]\n\n## [0.1.0] - 2026-01-01\n"
        self.assertEqual(check_releases(log, ["v0.1.0"], set()), [])
        self.assertEqual([r for r, _ in check_releases(log, ["v0.1.0", "v0.2.0"], set())], ["release-notes"])
        self.assertEqual(check_releases(log, ["v0.2.0"], {"release-notes"}), [])


if __name__ == "__main__":
    unittest.main()
