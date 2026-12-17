#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-only
"""Build a readable single batch installer from the PowerShell payload and pinned index."""
from hashlib import sha512
from pathlib import Path
ROOT=Path(__file__).resolve().parent
repo="deathcorporated/tikhaya-zastava"
tag="v1.0.0"
digest=sha512((ROOT/"modrinth.index.json").read_bytes()).hexdigest()
ps=(ROOT/"batch-payload.ps1").read_text(encoding="ascii")
assert '"' not in ps and "%" not in ps
payload=" ".join(line.strip() for line in ps.splitlines() if line.strip())
command=f'powershell.exe -NoLogo -NoProfile -Sta -Command "{payload}"'
assert len(command)<8191
result=[
 "@echo off",
 "rem SPDX-License-Identifier: GPL-3.0-only",
 "rem Tikhaya Zastava: opt-in install to a selected SKlauncher Fabric profile.",
 "setlocal DisableDelayedExpansion",
 f'set "ZASTAVA_LOCK_URL=https://raw.githubusercontent.com/{repo}/{tag}/modrinth.index.json"',
 f'set "ZASTAVA_LOCK_SHA512={digest}"',
 'set "ZASTAVA_VERIFY_ONLY=0"',
 'set "ZASTAVA_GAME_DIR=%~1"',
 'if /I "%~1"=="--verify-only" set "ZASTAVA_VERIFY_ONLY=1"',
 'echo Tikhaya Zastava - Minecraft 1.16.5 and Fabric 0.16.14',
 command,
 'set "ZASTAVA_RESULT=%ERRORLEVEL%"',
 'if not "%ZASTAVA_RESULT%"=="0" echo Installation stopped. Read the message above.',
 'if not defined ZASTAVA_NO_PAUSE pause',
 'exit /b %ZASTAVA_RESULT%',
]
(ROOT/"Install-Zastava.bat").write_bytes(("\r\n".join(result)+"\r\n").encode("ascii"))
print("Readable BAT length:",len(command),"bytes; lock SHA-512:",digest)
