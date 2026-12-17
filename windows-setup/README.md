# Tikhaya Zastava Windows installer
Original code: GPL-3.0-only. Requires Windows 10 or later on x64 and HTTPS Internet access; no PowerShell, Python, or .NET required. Minecraft Java 1.16.5 and Fabric Loader 0.16.14 are installed separately in SKlauncher. Choose the existing folder of that separate profile, close Minecraft first, paste the folder path into Setup, and type INSTALL. Does not need administrator rights or overwrite differing mods. No game files, mods, credentials or launcher shipped.

From verified Go 1.25.11 on a build host:
```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags '-s -w -buildid=' -o Zastava-Setup-Windows-x64.exe main.go
```
The unsigned executable may display Windows reputation warnings; use the official MRPACK or manual fallback if unsure. Go runtime license notices are in GO-LICENSE.

Optional verification, writing nothing to the game directory: run the EXE from a console with `--verify-only`.
