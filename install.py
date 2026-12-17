# SPDX-License-Identifier: GPL-3.0-only
import argparse, hashlib, json, os, re, shutil, tempfile, urllib.request
from pathlib import Path
base=Path(__file__).resolve().parent
p=argparse.ArgumentParser(description='Установка оригинальных модов Fabric в отдельный профиль')
p.add_argument('game_dir',type=Path)
a=p.parse_args()
dest=a.game_dir.resolve()
manifest=json.loads((base/'modrinth.index.json').read_text(encoding='utf-8'))
files=manifest['files']
if not files: raise SystemExit('Manifest empty')
mods=dest/'mods'
print('Каталог игры:',dest)
with tempfile.TemporaryDirectory() as stage:
 stage=Path(stage)
 for row in files:
  url,=row['downloads']; name=row['path']; sha=row['hashes']['sha512']
  if not re.fullmatch(r'mods/[A-Za-z0-9._+\-]+\.jar',name) or not re.fullmatch(r'[a-f0-9]{128}',sha) or not url.startswith('https://cdn.modrinth.com/data/'):
   raise SystemExit('Путь, источник или SHA-512 не прошли проверку')
  target=stage/name.split('/')[1]
  print('Загрузка:',target.name)
  with urllib.request.urlopen(urllib.request.Request(url,headers={'User-Agent':'Zastava-Fabric-Installer/1.0'}),timeout=60) as f:
   if not f.url.startswith('https://cdn.modrinth.com/data/'):raise SystemExit('Недопустимое перенаправление')
   data=f.read(row['fileSize']+1)
  if len(data)!=row['fileSize'] or hashlib.sha512(data).hexdigest()!=sha:
   raise SystemExit('Файл не прошёл проверку: '+target.name)
  target.write_bytes(data)
 mods.mkdir(parents=True,exist_ok=True)
 for f in stage.iterdir():
  final=mods/f.name
  if final.exists() and final.read_bytes()!=f.read_bytes():
   raise SystemExit('Не заменяю существующий мод: '+f.name)
 for f in stage.iterdir():
  final=mods/f.name
  if not final.exists():shutil.copyfile(f,final)
print('Готово. Выбери профиль Fabric 1.16.5 и создай обычный новый мир.')
