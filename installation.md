# Quick install steps — Go and F# on Windows

Follow these simple statements to download, install, and verify Go and F# on Windows.
---

## Go (Golang)

- Download the Windows MSI from https://go.dev/dl/ and run it.
- Open a new PowerShell and run: `go version`.
- If `go` is not found, ensure `%ProgramFiles%\Go\bin` is in PATH and reopen PowerShell.
- Create `main.go`, then run `go run main.go` to verify.
---

![alt text](image.png)

## F# (via .NET SDK)

- Install the .NET SDK from https://dotnet.microsoft.com/ or run `winget install -e --id Microsoft.DotNet.SDK.7`.
- Open a new PowerShell and run: `dotnet --info` and `dotnet --list-sdks`.
- Verify F# scripting: `dotnet fsi --help`.
- Create and run a sample: `dotnet new console -lang F# -o fs_demo; cd fs_demo; dotnet run`.
---
![alt text](image-1.png)

## Quick fixes

- If `go` is not found: check `%ProgramFiles%\Go\bin` is in PATH and reopen PowerShell.
- If `dotnet --list-sdks` shows nothing: reinstall the SDK (not only the runtime).
