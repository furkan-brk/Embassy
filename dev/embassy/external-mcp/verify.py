"""Read only the three Embassy entries and test their configured STDIO commands."""
import json
import os
from pathlib import Path
import subprocess
import tomllib

def check(name, conf):
    assert Path(conf["command"]).parent == Path(os.environ["LOCALAPPDATA"])/"Embassy/MCP"
    assert conf["args"][:2]==["--client",name]
    messages=[
        {"id":1,"method":"initialize","params":{"clientInfo":{"name":"embassy-check","version":"1.0"},"protocolVersion":"2025-06-18","capabilities":{}}},
        {"method":"notifications/initialized"},
        {"id":2,"method":"tools/list","params":{}},
        {"id":3,"method":"tools/call","params":{"name":"embassy_connect","arguments":{}}},
    ]
    p=subprocess.Popen([conf["command"],*conf["args"]],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True,encoding="utf-8")
    try:
        for msg in messages:
            p.stdin.write(json.dumps(dict(jsonrpc="2.0",**msg))+"\n")
            p.stdin.flush()
            if "id" not in msg:
                continue
            while True:
                response=json.loads(p.stdout.readline())
                if response.get("id")==msg["id"]:
                    break
            result=response["result"]
            if msg["id"]==2:
                assert any(tool["name"]=="embassy_connect" for tool in result["tools"])
            if msg["id"]==3:
                assert not result.get("isError"),result
                text=result["content"][0]["text"]
                status=json.loads(text.splitlines()[0])["status"]
                assert status=="connected" or (status=="wallet_required" and "http://127.0.0.1:18443/external/pair/" in text)
                print(name, "initialize, tools/list, embassy_connect OK:",status,flush=True)
    finally:
        p.stdin.close()
        try:
            p.wait(timeout=5)
        except subprocess.TimeoutExpired:
            p.kill()
            p.wait()

cx=Path(os.environ.get("CODEX_HOME",Path.home()/".codex"))/"config.toml"
check("codex",tomllib.loads(cx.read_text(encoding="utf-8-sig"))["mcp_servers"]["embassy"])
check("claude-code",json.loads((Path.home()/".claude.json").read_text(encoding="utf-8-sig"))["mcpServers"]["embassy"])
check("claude-desktop",json.loads((Path(os.environ["APPDATA"])/"Claude/claude_desktop_config.json").read_text(encoding="utf-8-sig"))["mcpServers"]["embassy"])
