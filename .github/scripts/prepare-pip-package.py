#!/usr/bin/env python3

import os
import shutil
import tarfile
from pathlib import Path

import tomlkit
from packaging.version import Version

ROOT = Path(__file__).resolve().parents[2]
PACKAGE_NAME = "MaaDebugger"


def get_required_env(name: str) -> str:
    value = os.environ.get(name)
    if not value:
        raise RuntimeError(f"Missing required environment variable: {name}")
    return value


def extract_artifact(artifact_dir: Path, artifact_name: str, target_os: str) -> Path:
    if target_os == "win32":
        return artifact_dir

    archive_path = artifact_dir / f"{artifact_name}.tar.gz"
    extract_dir = artifact_dir / "extracted"
    extract_dir.mkdir(parents=True, exist_ok=True)

    with tarfile.open(archive_path, "r:gz") as archive:
        archive.extractall(extract_dir, filter="data")

    return extract_dir / artifact_name


def find_binary(source_dir: Path, bin_name: str) -> Path:
    candidates = [
        path
        for path in source_dir.rglob(bin_name)
        if path.is_file() and len(path.relative_to(source_dir).parts) <= 2
    ]
    if not candidates:
        raise FileNotFoundError(
            f"Failed to locate {bin_name} under {source_dir}",
        )
    return candidates[0]


def main() -> None:
    artifact_dir = Path(get_required_env("ARTIFACT_DIR"))
    artifact_name = get_required_env("ARTIFACT_NAME")
    bin_name = get_required_env("BIN_NAME")
    target_os = get_required_env("TARGET_OS")
    release_version = get_required_env("RELEASE_VERSION")
    maafw_version = Version(get_required_env("MAAFW_VERSION"))

    package_dir = ROOT / "publish" / "pypi"
    package_target = package_dir / PACKAGE_NAME

    shutil.rmtree(package_target, ignore_errors=True)
    shutil.rmtree(package_dir / "dist", ignore_errors=True)
    shutil.rmtree(artifact_dir / "extracted", ignore_errors=True)
    package_target.mkdir(parents=True)
    (artifact_dir / "extracted").mkdir(parents=True, exist_ok=True)

    source_dir = extract_artifact(artifact_dir, artifact_name, target_os)
    bin_source = find_binary(source_dir, bin_name)

    shutil.copy2(package_dir / "__main__.py", package_target / "__main__.py")
    (package_target / "__init__.py").touch()
    shutil.copy2(bin_source, package_target / bin_name)
    os.chmod(package_target / bin_name, 0o755)
    for name in ("README.md", "LICENSE"):
        shutil.copy2(ROOT / name, package_dir / name)

    version = str(Version(release_version))
    pyproject_path = package_dir / "pyproject.toml"
    pyproject = tomlkit.parse(pyproject_path.read_text(encoding="utf-8"))
    pyproject["project"]["version"] = version
    pyproject["project"]["dependencies"] = [f"MaaFw>={maafw_version}"]
    pyproject_path.write_text(tomlkit.dumps(pyproject), encoding="utf-8")

    print(f"Prepared {PACKAGE_NAME} {version} for {artifact_name}")


if __name__ == "__main__":
    main()
