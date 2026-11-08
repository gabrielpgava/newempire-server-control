from __future__ import annotations

import os
import shutil
from pathlib import Path


_COPY_PATHS = (
    "pyproject.toml",
    "install.sh",
    "deploy",
)
GO_COPY_PATHS = (
    "go.mod",
    "go.sum",
    "cmd",
    "internal",
    "web/embed.go",
    "web/embed_test.go",
    "web/dist",
)
_EXCLUDED_NAMES = {
    ".git",
    ".quality",
    ".venv",
    "__pycache__",
    "coverage",
    "data",
    "mutants",
    "node_modules",
    ".stryker-tmp",
}


def _ignore(directory: str, names: list[str], *, allow_go_source: bool = False) -> list[str]:
    del directory
    return [
        name
        for name in names
        if name in _EXCLUDED_NAMES
        or (name.startswith((".env", "private", "secret")) and not (allow_go_source and name.endswith(".go")))
        or name.endswith((".key", ".db", ".db-shm", ".db-wal"))
    ]


def _reject_symlinks(path: Path) -> None:
    if path.is_symlink():
        raise ValueError(f"Refusing symlink in isolated workspace input: {path}")
    if not path.is_dir():
        return
    for directory, directories, files in os.walk(path, followlinks=False):
        for name in directories + files:
            candidate = Path(directory) / name
            if candidate.is_symlink():
                raise ValueError(f"Refusing symlink in isolated workspace input: {candidate}")


def copy_project_tree(
    source: Path, target: Path, copy_paths: tuple[str, ...] = _COPY_PATHS
) -> Path:
    source = source.resolve(strict=True)
    target = target.resolve()
    if target == source or target.is_relative_to(source):
        raise ValueError("Isolated workspace must be outside the source tree")
    if target.exists() and any(target.iterdir()):
        raise ValueError("Isolated workspace must be empty")
    target.mkdir(parents=True, exist_ok=True)

    for relative in copy_paths:
        origin = source / relative
        if not origin.exists():
            raise FileNotFoundError(f"Required isolated workspace input is missing: {relative}")
        _reject_symlinks(origin)
        destination = target / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        if origin.is_dir():
            ignore = _ignore
            if copy_paths == GO_COPY_PATHS:
                def ignore_go_workspace(directory: str, names: list[str]) -> list[str]:
                    relative_directory = Path(directory).relative_to(source)
                    if relative_directory == Path("internal"):
                        names = [name for name in names if name != "secrets"]
                    return _ignore(
                        directory,
                        names,
                        allow_go_source=relative_directory == Path("internal/secrets"),
                    )

                ignore = ignore_go_workspace
            shutil.copytree(origin, destination, ignore=ignore, symlinks=True)
        else:
            shutil.copy2(origin, destination, follow_symlinks=False)
        _reject_symlinks(destination)
    return target
