"""Build the six standalone release assets in a clean dist directory."""
import hashlib
import os
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parents[1]
TARGETS = [(system, arch) for system in ("windows", "linux", "darwin")
           for arch in ("amd64", "arm64")]


def main():
    dist = ROOT / "dist"
    dist.mkdir(exist_ok=True)
    if any(dist.iterdir()):
        raise SystemExit("Use an empty dist/ directory to avoid mixing releases")
    sums = []
    for system, arch in TARGETS:
        name = "ComputeHub-" + system + "-" + arch
        if system == "windows":
            name += ".exe"
        target = dist / name
        print("Building", name, flush=True)
        env = dict(os.environ, CGO_ENABLED="0", GOOS=system, GOARCH=arch)
        subprocess.run(["go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                        "-ldflags=-s -w", "-o", str(target), "./cmd/computehub"],
                       cwd=ROOT, env=env, check=True)
        sums.append(hashlib.sha256(target.read_bytes()).hexdigest() + "  " + name)
    (dist / "checksums.txt").write_bytes(("\n".join(sums) + "\n").encode("ascii"))


if __name__ == "__main__":
    main()
