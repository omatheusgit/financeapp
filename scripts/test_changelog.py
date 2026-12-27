"""Tests for scripts/changelog/collect.py on a throwaway repository."""
import pathlib
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent / "changelog"))
import collect  # noqa: E402


class CollectTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = pathlib.Path(tmp.name)
        (self.root / "changelog.d").mkdir()
        self.run_git("init", "-q")
        (self.root / "CHANGELOG.md").write_text("# Changelog\n\n## [Unreleased]\n", encoding="utf-8")

    def run_git(self, *args):
        subprocess.run(["git", "-C", str(self.root), "-c", "user.name=t", "-c", "user.email=t@example.com",
                        "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", *args], check=True)

    def commit(self, name, text, tag=None):
        (self.root / "changelog.d" / name).write_text(text, encoding="utf-8")
        self.run_git("add", "-A")
        self.run_git("commit", "-qm", name)
        if tag:
            self.run_git("tag", tag)

    def test_each_entry_goes_to_the_release_that_shipped_it(self):
        self.commit("1.md", "### Added\n- one\n", "v0.9.0")
        self.commit("2.md", "### Fixed\n- two\n", "v0.10.0")
        self.commit("3.md", "### Added\n- three\n")
        self.assertIn("- three", collect.notes(self.root))
        self.assertNotIn("- two", collect.notes(self.root))

        self.assertEqual(collect.collect(self.root), (["v0.9.0", "v0.10.0"], 2))
        text = (self.root / "CHANGELOG.md").read_text(encoding="utf-8")
        newer, older = text.split("## [0.10.0]")[1].split("## [0.9.0]")
        self.assertIn("- two", newer)
        self.assertIn("- one", older)
        self.assertNotIn("- three", text)
        self.assertTrue((self.root / "changelog.d" / "3.md").exists())

        self.assertEqual(collect.collect(self.root), ([], 0))
        self.assertEqual((self.root / "CHANGELOG.md").read_text(encoding="utf-8"), text)

    def test_only_new_lines_of_an_edited_entry_are_listed(self):
        self.commit("1.md", "### Added\n- one\n", "v1.0.0")
        self.commit("1.md", "### Added\n- one\n- more\n")
        notes = collect.notes(self.root)
        self.assertIn("- more", notes)
        self.assertNotIn("- one", notes)


if __name__ == "__main__":
    unittest.main()
