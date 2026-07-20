# Repository instructions

## Tool ownership

- Pixi owns Python 3.13, Python development tools, root tasks, and `pixi.lock`.
- Each Python subpackage's `pyproject.toml` and Hatchling configuration own its distribution metadata, runtime dependencies, and wheel contents.
- proto owns the Go and Buf versions declared in `.prototools`. Never add Go or Buf to `pixi.toml`.
- Go modules own Go dependencies through `go.mod` and `go.sum`.
- Buf owns schema lint policy and generation through `buf.yaml` and `buf.gen.yaml`.
- Do not run bare `pip install`. Use the owning metadata and lock workflow below.

Add a runtime Python dependency to the owning package's `[project.dependencies]` first, then run `pixi lock`. For example, worker runtime dependencies belong in `python/worker/pyproject.toml`; SDK runtime dependencies belong in `apis/sdk/python/pyproject.toml`. Use `pixi add --pypi` only for environment-only development dependencies that should not be emitted as wheel metadata.

## Required checks

Run all regular gates from the repository root:

```bash
pixi run --locked check
go test ./...
go vet ./...
buf lint
```

Use locked Pixi commands in automation and before handoff. Ruff and ty cover handwritten Python plus the Skill runtime scripts; generated Python under `apis/sdk/python/src` is excluded by configuration.

Generated SDKs are committed artifacts. Never hand-edit generated files, and commit schema and generated SDK changes together. `buf generate` alone cannot reveal stale outputs from a removed or renamed schema. The authoritative drift gate deletes only known generated patterns before regeneration, then checks both tracked and untracked files:

```bash
find apis/sdk/go -type f -name '*.pb.go' -delete
find apis/sdk/python/src -type f \( \
  -name '*_pb2.py' -o \
  -name '*_pb2.pyi' -o \
  -name '*_pb2_grpc.py' \
\) -delete
buf generate
git diff --exit-code -- apis/sdk
test -z "$(git ls-files --others --exclude-standard -- apis/sdk)"
```

Commit, stash, or back up existing generated work before that cleanup so the worktree is recoverable if generation fails. CI implements the same sequence in [`.github/workflows/ci.yml`](.github/workflows/ci.yml).

## Skills

- [`.agents/skills/use-docker-buildx-for-building/SKILL.md`](.agents/skills/use-docker-buildx-for-building/SKILL.md) defines the evidence-driven Docker Buildx build, load, and smoke-check workflow. Read it before building or validating a repository component image.

Torch is optional and must remain absent from the default manifests and lockfile.

- [`.agents/skills/use-pixi/SKILL.md`](.agents/skills/use-pixi/SKILL.md) defines Pixi environment and dependency workflows.
- [`.agents/skills/setup-torch/SKILL.md`](.agents/skills/setup-torch/SKILL.md) detects the host and selects a backend before any change.
- [`.agents/skills/install-torch/SKILL.md`](.agents/skills/install-torch/SKILL.md) owns aligned Torch-family versions, package-index selection, and installation verification.

## CI, editor, and template rules

- Keep third-party GitHub Actions pinned to full commit SHAs. Keep setup-pixi in locked mode and preserve explicit proto/Pixi version requests.
- The current setup-toolchain action has a documented runtime bootstrap trust boundary; do not claim the complete CI toolchain is immutable. See the root README and workflow comments.
- Keep `.vscode` settings portable. Do not commit absolute interpreter or tool paths; document ownership changes in [`.vscode/README.md`](.vscode/README.md).
- Do not add an initializer script. Rename template identifiers manually and review generated paths, package metadata, module files, and locks.
