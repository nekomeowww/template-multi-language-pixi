# VS Code setup

Install the recommended extensions, then install each toolchain with its owning environment manager:

```bash
proto install
pixi install --locked
```

- `proto` reads `.prototools` and owns the pinned Go and Buf installations.
- Pixi reads `pixi.toml` and `pixi.lock` and owns Python 3.13, Python tools, and the local Python packages.
- Buf reads `buf.yaml` and `buf.gen.yaml` and owns Protobuf policy and SDK generation.

When VS Code asks for a Python interpreter, select the Pixi environment for editor analysis:

- macOS/Linux: `.pixi/envs/default/bin/python`
- Windows: `.pixi\envs\default\python.exe`

The interpreter selection is only for VS Code integration. Run commands through the owning tool so their pinned configuration remains authoritative:

```bash
pixi run --locked check
go test ./...
go vet ./...
buf lint
buf generate
```

Do not hardcode an absolute interpreter, Go binary, or Buf binary path. Files under `apis/sdk` are generated and committed for consumers, but should never be edited manually; change the contracts under `apis/proto` and regenerate them with Buf.
