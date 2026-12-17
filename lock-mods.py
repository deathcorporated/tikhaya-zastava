#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-only
"""Rebuild the Minecraft/Fabric install lock from pinned official releases."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.parse import urlparse
from urllib.request import Request,urlopen
import json
import re

ROOT=Path(__file__).resolve().parent
MC="1.16.5"
LOADER="0.16.14"
MODS=[
    ("FerriteCore","ferrite-core","3UkWIj4a","экономия памяти"),
    ("Lithium","lithium","rvsW1zhb","оптимизация игровой логики"),
    ("Campfire Spawn and Tweaks","campfire-spawn-and-tweaks","p0mL3FSW","разжечь костёр и выбрать его временной базой"),
    ("Better Than Mending","better-than-mending","botD0Qv4","починка инструментов с «Починкой» за опыт"),
    ("AppleSkin","appleskin","8N1HVFeQ","сколько еды и насыщения даст продукт"),
    ("Mouse Tweaks","mouse-tweaks","ILp7UQip","перекладывание вещей в инвентаре"),
    ("Fabric API","fabric-api","IQ3UGSc2","библиотека для модов"),
    ("Collective","collective","diqQmTlH","библиотека Campfire Spawn and Tweaks"),
]
def load(url):
    req=Request(url,headers={"User-Agent":"Zastava-Fabric/1.0 public modpack metadata"})
    with urlopen(req,timeout=28) as handle:
        return json.load(handle)
def get(spec):
    name,slug,pin,role=spec
    rel=load(f"https://api.modrinth.com/v2/version/{pin}")
    assert rel["id"]==pin and "fabric" in rel["loaders"] and MC in rel["game_versions"],name
    project=load(f'https://api.modrinth.com/v2/project/{rel["project_id"]}')
    assert project["slug"].lower()==slug.lower(), (name,project["slug"])
    supported=[f for f in rel["files"] if f["filename"].endswith(".jar")]
    jar=next((f for f in supported if f["primary"]),None)
    if jar is None:
        assert len(supported)==1,(name,supported)
        jar=supported[0]
    fname=jar["filename"]
    assert re.fullmatch(r"[A-Za-z0-9_.+-]+\.jar",fname), fname
    url=jar["url"]
    parsed=urlparse(url)
    assert parsed.scheme=="https" and parsed.netloc=="cdn.modrinth.com",url
    assert re.fullmatch(r"[a-f0-9]{128}",jar["hashes"]["sha512"]),name
    assert re.fullmatch(r"[a-f0-9]{40}",jar["hashes"]["sha1"]),name
    lock={"path":f"mods/{fname}","hashes":jar["hashes"],
          "env":{"client":"required","server":"unsupported"},"downloads":[url],"fileSize":jar["size"]}
    return spec,rel,project,lock
with ThreadPoolExecutor(max_workers=8) as pool:
    rows=list(pool.map(get,MODS))
by_id={rel["project_id"]: rel["id"] for _,rel,_,_ in rows}
for _,rel,_,_ in rows:
    for dep in rel["dependencies"]:
        if dep["dependency_type"]=="required":
            assert dep["project_id"] in by_id and dep["version_id"] in (None,by_id[dep["project_id"]]), (rel["id"],dep)
meta=load(f"https://meta.fabricmc.net/v2/versions/loader/{MC}/{LOADER}")
assert meta["loader"]["version"]==LOADER
index={"formatVersion":1,"game":"minecraft","versionId":"1.0.0","name":"Тихая застава",
       "summary":"Лёгкий vanilla+ Fabric 1.16.5 для случайного мира: костёр, инструменты и полезный инвентарь.",
       "files":[lock for _,_,_,lock in rows],
       "dependencies":{"minecraft":MC,"fabric-loader":LOADER}}
table=["# Состав «Тихой заставы»",
       "",
       f"Клиент Minecraft Java {MC}, Fabric Loader {LOADER}, Java 8. Версии и SHA-512 записаны в `modrinth.index.json`.",
       "JAR не распространяются в архиве: все ссылки ведут на официальные страницы/файлы авторов на Modrinth.",
       "",
       "| Мод | Закреплённая версия | Зачем | Лицензия на странице проекта |",
       "|---|---|---|---|",
]
for (name,slug,pin,role),rel,project,_ in rows:
    lic=project.get("license",{}).get("id","см. страницу автора")
    table.append(f"| [{name}](https://modrinth.com/mod/{slug}/version/{pin}) | {rel['version_number']} | {role} | {lic} |")
table+=["","Без Sodium и OptiFine в базовом комплекте: не требуется менять ванильный рендер.","Шейдеров, HD-текстур, готового мира и обязательных квестовых датапаков нет."]
(ROOT/"MODS.md").write_text("\n".join(table)+"\n",encoding="utf-8")
(ROOT/"modrinth.index.json").write_text(json.dumps(index,ensure_ascii=False,indent=2)+"\n",encoding="utf-8")
print("Pinned and validated catalog metadata:",len(rows),"mods,",sum(row[3]["fileSize"] for row in rows),"bytes")
