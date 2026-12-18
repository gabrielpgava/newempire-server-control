from __future__ import annotations

import inspect
from pathlib import Path
from typing import Any


def _normalize_trampoline_module_names(module: Any, source_module_name: str) -> None:
    imported_name = module.__name__

    def normalize(function: Any) -> None:
        if inspect.isfunction(function) and function.__module__ == imported_name:
            function.__module__ = source_module_name

    for value in vars(module).values():
        normalize(value)
        if not inspect.isclass(value):
            continue
        if value.__module__ == imported_name:
            value.__module__ = source_module_name
        for member in vars(value).values():
            if isinstance(member, (classmethod, staticmethod)):
                member = member.__func__
            if isinstance(member, property):
                for function in (member.fget, member.fset, member.fdel):
                    normalize(function)
            else:
                normalize(member)


def use_pristine_deployment_test_fixtures(items: list[Any], mutants_dir: Path) -> None:
    mutants_dir = mutants_dir.resolve(strict=True)
    workspace = mutants_dir.parent
    fixture_dir = workspace / "deploy"
    if mutants_dir.name != "mutants" or not fixture_dir.is_dir():
        raise ValueError("Mutmut bootstrap fixtures require its isolated mutants workspace")

    bootstrap_test = mutants_dir / "deploy/test_bootstrap.py"
    installer_test = mutants_dir / "deploy/test_installer_entrypoint.py"
    bootstrap_path = mutants_dir / "deploy/bootstrap.py"
    for item in items:
        module = getattr(item, "module", None)
        if module is None or not getattr(module, "__file__", None):
            continue
        source_path = Path(module.__file__).resolve()
        if source_path == bootstrap_test:
            bootstrap = getattr(module, "bootstrap", None)
            if bootstrap is None or Path(bootstrap.__file__).resolve() != bootstrap_path:
                raise ValueError("Mutmut must keep the instrumented bootstrap module under test")
            _normalize_trampoline_module_names(
                bootstrap,
                ".".join(bootstrap_path.relative_to(mutants_dir).with_suffix("").parts),
            )
            # The instrumented installer doubles as a download fixture; test against pristine bytes.
            module.HERE = fixture_dir
        elif source_path == installer_test:
            if not (workspace / "install.sh").is_file():
                raise ValueError("Mutmut workspace is missing the root installer fixture")
            # install.sh is not mutated, so its entrypoint test uses the pristine deployment tree.
            module.ROOT = workspace


def pytest_collection_modifyitems(items: list[Any]) -> None:
    use_pristine_deployment_test_fixtures(items, Path.cwd())
