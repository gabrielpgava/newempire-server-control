import tempfile
import unittest
from pathlib import Path

from mutmut_runner import GO_COPY_PATHS, copy_project_tree


class CopyProjectTreeTests(unittest.TestCase):
    def test_copies_required_sources_but_excludes_mutable_and_secret_data(self):
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory) / "source"
            target = Path(directory) / "copy"
            files = {
                "pyproject.toml": "[tool.mutmut]\n",
                "install.sh": "echo test\n",
                "deploy/install.py": "print('source')\n",
                "deploy/test_bootstrap.py": "print('test')\n",
                "scripts/tests/test_governance_audit.py": "print('test')\n",
                "scripts/governance-audit.sh": "exit 0\n",
                ".ai/context/project-status.md": "bootstrap: done\n",
                "web/src/App.tsx": "export {}\n",
                ".env": "DO_NOT_COPY=secret\n",
                "private.key": "do not copy\n",
                ".git/HEAD": "ref: refs/heads/main\n",
                ".quality/bin/tool": "generated\n",
                "mutants/stale.py": "stale\n",
                "web/node_modules/package.json": "{}\n",
                "scripts/quality/.venv/bin/python": "generated\n",
            }
            for relative, contents in files.items():
                path = source / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(contents)

            copy_project_tree(source, target)

            for relative in (
                "pyproject.toml",
                "install.sh",
                "deploy/install.py",
                "deploy/test_bootstrap.py",
            ):
                self.assertTrue((target / relative).is_file(), relative)
            for relative in (
                ".env",
                "private.key",
                ".git/HEAD",
                ".quality/bin/tool",
                "mutants/stale.py",
                "web/node_modules/package.json",
                "scripts/quality/.venv/bin/python",
                "scripts/tests/test_governance_audit.py",
                "scripts/governance-audit.sh",
                ".ai/context/project-status.md",
                "web/src/App.tsx",
            ):
                self.assertFalse((target / relative).exists(), relative)
            self.assertEqual((source / "deploy/install.py").read_text(), "print('source')\n")

    def test_refuses_symlinks_in_copied_source(self):
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory) / "source"
            target = Path(directory) / "copy"
            for relative in (
                "pyproject.toml",
                "install.sh",
                "deploy/install.py",
                "deploy/test_bootstrap.py",
            ):
                path = source / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text("fixture\n", encoding="utf-8")
            outside = Path(directory) / "outside.py"
            outside.write_text("secret = True\n", encoding="utf-8")
            (source / "deploy/external.py").symlink_to(outside)

            with self.assertRaisesRegex(ValueError, "symlink"):
                copy_project_tree(source, target)


    def test_copies_only_explicit_go_workspace_inputs(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory) / "source"
            root.mkdir()
            target = Path(directory) / "workspace"
            go_paths = (
                "go.mod",
                "go.sum",
                "cmd/control/main.go",
                "internal/database/database.go",
                "internal/secrets/secrets.go",
                "web/embed.go",
                "web/embed_test.go",
                "web/dist/index.html",
            )
            ignored_paths = (
                "cmd/control/.env",
                "internal/secrets/secret.key",
                "internal/secrets/.env",
                "internal/data/server.db",
                "web/node_modules/pkg/index.js",
                ".quality/reports/summary.json",
            )
            for relative in go_paths + ignored_paths:
                path = root / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(relative)

            copy_project_tree(root, target, GO_COPY_PATHS)

            for relative in go_paths:
                self.assertTrue((target / relative).is_file(), relative)
            for relative in ignored_paths:
                self.assertFalse((target / relative).exists(), relative)
            self.assertTrue(all((root / relative).is_file() for relative in go_paths + ignored_paths))


if __name__ == "__main__":
    unittest.main()
