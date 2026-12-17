# SPDX-License-Identifier: GPL-3.0-only
from pathlib import Path
import json, zipfile
from html import escape
base=Path(__file__).resolve().parent
dist=base/'dist'; dist.mkdir(exist_ok=True)
index=base/'modrinth.index.json'
data=json.loads(index.read_text(encoding='utf-8'))
assert data['dependencies']['minecraft']=='1.16.5' and len(data['files'])>=2
assert len({x['path'] for x in data['files']})==len(data['files'])
def pack(name,items):
 with zipfile.ZipFile(dist/name,'w',zipfile.ZIP_DEFLATED) as z:
  for path in sorted(set(items)):
   rel=path.relative_to(base).as_posix()
   info=zipfile.ZipInfo(rel,(2020,1,1,0,0,0))
   info.compress_type=zipfile.ZIP_DEFLATED
   info.external_attr=(0o100755 if rel=='install.sh' else 0o100644)<<16
   z.writestr(info,path.read_bytes())
 with zipfile.ZipFile(dist/name) as z:
  assert z.testzip() is None and not any(n.endswith(('.jar','.mca','.dat')) for n in z.namelist())
rows=[]
for row in data['files']:
 name=row['path'].split('/')[-1]
 url,=row['downloads']
 sha=row['hashes']['sha512']
 rows.append(f'<tr><td><a href="{escape(url, quote=True)}">{escape(name)}</a></td><td><code>{escape(sha)}</code></td></tr>')
(base/'DOWNLOADS.html').write_text('<!doctype html><html lang="ru"><meta charset="utf-8"><title>Тихая застава: загрузки</title><style>body{font:1rem system-ui;margin:2rem;max-width:85rem}td,th{border-bottom:1px solid #aaa;padding:.7rem;text-align:left}code{overflow-wrap:anywhere}</style><h1>Тихая застава: официальные загрузки</h1><p>В SKlauncher открой папку отдельного профиля Fabric 1.16.5. Скачай все восемь JAR и положи их в его папку mods. SHA-512 можно сверить в PowerShell командой Get-FileHash -Algorithm SHA512 -LiteralPath "путь-к-файлу".</p><table><thead><tr><th>Файл с Modrinth</th><th>SHA-512</th></tr></thead><tbody>'+''.join(rows)+'</tbody></table></html>',encoding='utf-8')
overrides=[p for p in (base/'overrides').rglob('*') if p.is_file()]
files=[base/name for name in ('README.md','INSTALL.md','DOWNLOADS.html','MODS.md','STORY.md','LICENSE','LICENSING.md','install.sh','install.py','install.ps1','Install-Zastava.bat','batch-payload.ps1','build-bat.py','package.py','lock-mods.py') if (base/name).is_file()]
pack('Zastava-Fabric-1.16.5.mrpack',[index,*overrides])
pack('Zastava-Fabric-1.16.5-Manual.zip',[index,*files,*overrides])
