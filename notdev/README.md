# NotDev integration layer

This directory contains the NotDev application adapters that use this repository as
their Xray-core implementation. The core itself remains at the repository root.

## Layout

- `xray/`: Go API, Windows desktop process host, Aether/Firefox/Tor/Psiphon
  process integration, SSH proxy helper, and scanner bridge.
- `scanner/`: independent endpoint scanner module.
- `networking/`: DNS and ECH networking helpers.

The Xray adapter module is `notdev/xray`. Its local replacement points to this
repository root (`github.com/xtls/xray-core => ../..`), so the application does
not need a vendored `xray/third_party/xray-core` directory.

## Validation

From the repository root:

```sh
go test ./infra/conf/...
go test ./transport/internet/finalmask/...
go -C notdev/networking test ./...
go -C notdev/scanner test ./...
go -C notdev/xray test ./...
```

Windows desktop host:

```powershell
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go -C notdev/xray build -trimpath -buildvcs=false -o notdev-desktop.exe ./cmd/notdev-desktop
```

The desktop host is deliberately kept separate from core packages. Platform
features must be wired through the adapter only when the target platform and
application mode support them.
