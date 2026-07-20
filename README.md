# Go + Python + Protobuf Pixi template

A cross-platform template for Go, Python, and Protobuf/gRPC, with each toolchain managed and locked by its owning tool.

The default Python version is 3.13. Go 1.26.5 and Buf 1.72.0 are pinned in `.prototools`, while Pixi resolves the Python environment for `linux-64`, `win-64`, and `osx-arm64`.

## Start here

Install [Pixi](https://pixi.sh/latest/installation/) and [proto](https://moonrepo.dev/docs/proto/install), then install the pinned environments:

```bash
proto install
pixi install --locked
```

`proto install` provides the repository's Go and Buf versions. `pixi install --locked` installs Python 3.13 and the locked Python development environment.

Run the regular checks from the repository root:

```bash
pixi run --locked check
go test ./...
go vet ./...
buf lint
```

The Pixi check formats, lints, and type-checks handwritten Python and Skill runtime code, runs the Python tests, and builds both Python distributions.

### Check generated SDK drift

`buf generate` overwrites files it emits, but does not prove that obsolete generated files have disappeared. CI performs a clean-room generation check: it deletes only the known generated file patterns, regenerates them, and rejects both tracked changes and new untracked files.

Run the same gate from a POSIX shell:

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

See [`.github/workflows/ci.yml`](.github/workflows/ci.yml) for the authoritative CI implementation. Before running the cleanup commands, make the generated worktree recoverable by committing it, stashing it, or backing it up. The commands intentionally delete generated files before recreating them, and a failed generation must not destroy local work.

## Environment ownership

| Area | Owner | Configuration |
| --- | --- | --- |
| Python interpreter, development tools, tasks, and environment lock | Pixi | `pixi.toml`, `pixi.lock` |
| Python distribution metadata, runtime dependencies, and wheel contents | Each package's pyproject with Hatchling | `python/worker/pyproject.toml`, `apis/sdk/python/pyproject.toml` |
| Go and Buf executable versions | proto | `.prototools` |
| Go module dependencies and checksums | Go modules | `go.mod`, `go.sum` |
| Protobuf schema policy and generation plugins | Buf | `buf.yaml`, `buf.gen.yaml` |
| CI bootstrap for proto and Pixi | GitHub Actions | `.github/workflows/ci.yml` |

Do not install Go or Buf through Pixi. Do not use bare `pip install`: it bypasses the repository metadata and lockfile.

For a Python runtime dependency, edit the owning distribution first:

- Worker dependency: `python/worker/pyproject.toml` under `[project.dependencies]`.
- Generated SDK package dependency: `apis/sdk/python/pyproject.toml` under `[project.dependencies]`.

Then run `pixi lock` so the development environment resolves the package's updated metadata. Use `pixi add --pypi <package>` only for an environment-only development dependency that should not appear in a built wheel's `Requires-Dist` metadata.

## Generated SDK workflow

1. Edit the source contract under `apis/proto`.
2. Run `buf lint`.
3. Run the clean-room generation gate above when checking for drift. For an ordinary local iteration with no removed schemas, `buf generate` is sufficient to refresh current outputs.
4. Run `go mod tidy`, `go test ./...`, `go vet ./...`, and `pixi run --locked check`.
5. Review the generated imports and commit the schema and generated SDK changes together.

Do not hand-edit generated `*.pb.go`, `*_pb2.py`, `*_pb2.pyi`, or `*_pb2_grpc.py` files. The BSR generator entries in `buf.gen.yaml` use exact plugin versions and revisions; update those pins deliberately and review the resulting SDK diff.

## Layout

```text
apis/proto/       source Protobuf contracts
apis/sdk/go/      committed generated Go SDK
apis/sdk/python/  generated Python SDK and distribution metadata
cmd/              Go commands
internal/         handwritten Go packages
python/worker/    handwritten Python worker distribution
.agents/skills/   Pixi, Docker Buildx, and optional Torch guidance
.github/          cross-platform checks and generated-code drift gate
.vscode/          shared editor recommendations
```

For editor ownership, recommended extensions, and interpreter selection, see the [VS Code setup guide](.vscode/README.md).

## Docker image builds

This template does not prescribe a Dockerfile. When a repository created from it adds one, use [`$use-docker-buildx-for-building`](.agents/skills/use-docker-buildx-for-building/SKILL.md) to inspect the repository and derive the Dockerfile, build context, image identity, explicit target platform, loaded image, and bounded runtime smoke check instead of guessing those values.

## Optional Torch setup

Torch is intentionally absent from the default manifests and lockfile. Use the repository Skills when a project created from this template needs it:

- [`use-pixi`](.agents/skills/use-pixi/SKILL.md) explains Pixi ownership, manifests, locks, platforms, and tasks.
- [`setup-torch`](.agents/skills/setup-torch/SKILL.md) detects the host and available accelerator first. NVIDIA checks use `nvidia-smi` or `nvtop` when available and degrade safely when they are not installed.
- [`install-torch`](.agents/skills/install-torch/SKILL.md) aligns `torch`, `torchvision`, and `torchaudio`, then selects and verifies the appropriate package index.

Host detection informs the choice; it does not modify the environment. Keep Go and Buf under proto when adding Torch to Pixi.

## After creating a repository from this template

This template deliberately has no initializer script. Rename it manually so every language boundary remains reviewable:

1. Change this README's title and description. Update the Pixi workspace `name`, `description`, and `authors` in `pixi.toml`.
2. Change the module path in `go.mod`, every Go import that uses the old module, and the Protobuf `go_package` option in `apis/proto/template/v1/echo.proto`.
3. If the API identity changes, rename the Protobuf `package`, service namespace, and source directories. Update all generated-SDK consumers in Go and Python.
4. Rename the `template-apis` and `python-worker` distribution names as needed. Also update their import-package directories and imports, tests, Hatch wheel `packages` paths, `py.typed` locations, the worker's SDK dependency, and the editable dependency keys and paths in `pixi.toml`.
5. Preserve the existing MIT copyright notice. Add or update author entries without deleting the original notice.
6. Search tracked files for residual template identities:

   ```bash
   git grep -n -E 'template-multi-language-pixi|template-apis|python-worker|python_worker|template\.v1|Neko Ayaka' -- .
   ```

7. Run the clean-room SDK regeneration above, then `go mod tidy`, `pixi lock`, and all regular checks.
8. Review the complete diff, especially generated import paths, package metadata, `go.mod`, and `pixi.lock`, before committing.

## CI supply-chain boundary

CI pins GitHub Actions to immutable commit SHAs and requests a pinned proto version. However, `moonrepo/setup-toolchain` v0.6.4 internally downloads the proto installer from the `moonrepo/moon` `master` branch at runtime. For a higher-assurance environment, review that upstream bootstrap path or replace it with a checksum-verified proto installation; the current workflow should not be treated as a fully immutable bootstrap chain.
