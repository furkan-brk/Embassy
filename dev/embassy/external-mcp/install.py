"""Merge the Embassy entry into the three current-user MCP configurations."""
import datetime
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tomllib

root = Path(__file__).resolve().parents[3]
dest = Path(os.environ["LOCALAPPDATA"]) / "Embassy/MCP"
dest.mkdir(exist_ok=True, parents=True)
bridge = root / "build/mcp-local/embassy-mcp.exe"
digest = hashlib.sha256(bridge.read_bytes()).hexdigest()
exe = dest / f"embassy-mcp-{digest[:12]}.exe"
if not exe.exists():
    shutil.copyfile(bridge, exe)
if hashlib.sha256(exe.read_bytes()).hexdigest() != digest:
    raise ValueError("Unexpected bridge digest")
ca = dest / "ca.pem"
desktop = Path(os.environ["APPDATA"]) / "Claude/claude_desktop_config.json"
codex = Path(os.environ.get("CODEX_HOME", Path.home()/".codex")) / "config.toml"
claude = Path.home() / ".claude.json"
stamp = datetime.datetime.now().strftime("%Y%m%d-%H%M%S")
clients = [(desktop,"claude-desktop"), (codex,"codex"), (claude,"claude-code")]

def config(path):
    if not path.exists():
        return {}
    data=path.read_text(encoding="utf-8-sig")
    return tomllib.loads(data) if path==codex else json.loads(data)

def entry(path):
    return config(path).get("mcp_servers" if path==codex else "mcpServers",{}).get("embassy")

for path,client in clients:
    row=entry(path)
    if row and Path(row.get("command","")).parent != dest:
        raise SystemExit("Unrelated embassy entry in "+str(path))
    if path.exists():
        shutil.copy2(path,str(path)+".pre-embassy-"+stamp)
shutil.copyfile(root/"dev/embassy/certs/ca.pem",ca)
for path,client in clients:
    args=["--client",client,"--ca",str(ca)]
    wanted={"command":str(exe),"args":args}
    old=entry(path)
    if old and all(old.get(k)==v for k,v in wanted.items()):
        continue
    if path==desktop:
        path.parent.mkdir(exist_ok=True, parents=True)
        data=config(path)
        data.setdefault("mcpServers",{})["embassy"]=wanted
        tmp=path.with_suffix(".embassy.tmp")
        tmp.write_text(json.dumps(data,ensure_ascii=False,indent=2)+"\n",encoding="utf-8")
        os.replace(tmp,path)
    elif path==codex:
        subprocess.run([shutil.which("codex"),"mcp","add","embassy","--",str(exe),*args],check=True)
    else:
        if old:
            subprocess.run(["claude","mcp","remove","--scope","user","embassy"],check=True)
        subprocess.run(["claude","mcp","add","--scope","user","--transport","stdio","embassy","--",str(exe),*args],check=True)
    if not all((entry(path) or {}).get(k)==v for k,v in wanted.items()):
        raise RuntimeError("Verify "+str(path))
print("Restart clients and call embassy_connect. Backup suffix .pre-embassy-"+stamp)
