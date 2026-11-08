import tempfile
import unittest
from pathlib import Path
from types import ModuleType, SimpleNamespace

from mutmut_fixtures import use_pristine_deployment_test_fixtures


class MutmutFixtureTests(unittest.TestCase):
    def test_normalizes_trampoline_names_to_mutmut_source_module_path(self):
        with tempfile.TemporaryDirectory() as directory:
            workspace = Path(directory)
            mutants = workspace / "mutants"
            (mutants / "deploy").mkdir(parents=True)
            (workspace / "deploy").mkdir()
            test_file = mutants / "deploy/test_bootstrap.py"
            bootstrap_file = mutants / "deploy/bootstrap.py"
            test_file.touch()
            bootstrap_file.touch()

            bootstrap = ModuleType("bootstrap")
            bootstrap.__file__ = str(bootstrap_file)
            exec("def download(): pass\nclass Client:\n    def request(self): pass", bootstrap.__dict__)
            module = SimpleNamespace(
                __file__=str(test_file),
                HERE=mutants / "deploy",
                bootstrap=bootstrap,
            )

            use_pristine_deployment_test_fixtures([SimpleNamespace(module=module)], mutants)

            self.assertEqual(bootstrap.download.__module__, "deploy.bootstrap")
            self.assertEqual(bootstrap.Client.__module__, "deploy.bootstrap")
            self.assertEqual(bootstrap.Client.request.__module__, "deploy.bootstrap")

    def test_uses_original_bootstrap_bytes_but_keeps_instrumented_module(self):
        with tempfile.TemporaryDirectory() as directory:
            workspace = Path(directory)
            mutants = workspace / "mutants"
            original_deploy = workspace / "deploy"
            (mutants / "deploy").mkdir(parents=True)
            original_deploy.mkdir()
            test_file = mutants / "deploy/test_bootstrap.py"
            bootstrap_file = mutants / "deploy/bootstrap.py"
            test_file.touch()
            bootstrap_file.touch()
            bootstrap = ModuleType("bootstrap")
            bootstrap.__file__ = str(bootstrap_file)
            module = SimpleNamespace(
                __file__=str(test_file),
                HERE=mutants / "deploy",
                bootstrap=bootstrap,
            )

            use_pristine_deployment_test_fixtures([SimpleNamespace(module=module)], mutants)

            self.assertEqual(module.HERE, original_deploy.resolve())
            self.assertEqual(Path(module.bootstrap.__file__), bootstrap_file)

    def test_uses_original_tree_for_the_unmutated_root_installer_test(self):
        with tempfile.TemporaryDirectory() as directory:
            workspace = Path(directory)
            mutants = workspace / "mutants"
            (mutants / "deploy").mkdir(parents=True)
            (workspace / "deploy").mkdir()
            (workspace / "install.sh").touch()
            test_file = mutants / "deploy/test_installer_entrypoint.py"
            test_file.touch()
            module = SimpleNamespace(__file__=str(test_file), ROOT=mutants)

            use_pristine_deployment_test_fixtures([SimpleNamespace(module=module)], mutants)

            self.assertEqual(module.ROOT, workspace.resolve())

    def test_rejects_a_non_mutmut_workspace(self):
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(ValueError, "isolated mutants workspace"):
                use_pristine_deployment_test_fixtures([], Path(directory))


if __name__ == "__main__":
    unittest.main()
