#!/usr/bin/env python3
"""F-FND-01: the Embassy node must not pull in platform credit / marketplace code.

Go: `go list -deps ./cmd/mcpbase` (the node binary) may not contain any
package from the platform service modules or the credit/marketplace shared
packages below. Dart: the transitive import graph of
apps/embassy/lib/main.dart may not reach a credit / marketplace file.

Exit 1 with the offending import chain on a violation.
"""
import os
import re
import subprocess
import sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))

GO_ENTRY = ("services/mcpbase-service", "./cmd/mcpbase")
GO_BANNED_PREFIXES = [
    # Platform services: marketplace, credits, guilds, workflows, auth issuer.
    "github.com/agenttale/agent-service",
    "github.com/agenttale/workspace-service",
    "github.com/agenttale/guild-service",
    "github.com/agenttale/auth-service",
    "github.com/agenttale/aipipeline-service",
    "github.com/agenttale/assistant-service",
    "github.com/agenttale/lore-service",
    "github.com/agenttale/core-service",
    "github.com/agenttale/embassy-service/mcpbridge",
    # The platform's Temporal job workflows. The rules they run (package
    # embassyjobs) are shared with the node's Temporal-free engine (ADR-K19).
    "github.com/agenttale/embassy-service/embassyjobs/jobwf",
    # The node runs no Temporal worker.
    "go.temporal.io/sdk/worker",
    # Shared packages that only serve the marketplace / credit economy.
    "github.com/agenttale/shared/pkg/gamification",
    "github.com/agenttale/shared/pkg/imagedeck",
    "github.com/agenttale/shared/pkg/search",
    "github.com/agenttale/shared/pkg/circle",
]

DART_ENTRY = "apps/embassy/lib/main.dart"
# Every workspace package resolves (so the walk sees the whole graph); the
# platform feature packages are banned outright, and inside allowed packages
# any marketplace path is banned. Shared core widgets (credit chip, models)
# are not marketplace logic and stay allowed. So is agent_tale_forge, which only
# draws the Dungeon Master characters; its imports are still walked.
DART_PACKAGES = {"embassy_node_app": "apps/embassy/lib"}
for _name in os.listdir(os.path.join(ROOT, "apps/packages")):
    if os.path.isdir(os.path.join(ROOT, "apps/packages", _name, "lib")):
        DART_PACKAGES[_name] = f"apps/packages/{_name}/lib"
DART_BANNED_PACKAGES = {"agent_tale_marketplace_ui", "agent_tale_guild_ui", "agent_tale_legend_ui",
                        "agent_tale_lore_ui", "agent_tale_assistant_ui",
                        "agent_tale_forge_fx", "finter_tail_ui"}
DART_BANNED_PATHS = re.compile(r"(^|/)(marketplace|store)(/|_)", re.I)
IMPORT_RE = re.compile(r"""^\s*(?:import|export|part)\s+['"]([^'"]+)['"]""", re.M)


def check_go():
    mod, pkg = GO_ENTRY
    out = subprocess.run(["go", "list", "-deps", pkg], cwd=os.path.join(ROOT, mod),
                         capture_output=True, text=True, check=True).stdout.split()
    bad = [p for p in out if any(p == b or p.startswith(b + "/") for b in GO_BANNED_PREFIXES)]
    for p in bad:
        why = subprocess.run(["go", "mod", "why", "-m", p], cwd=os.path.join(ROOT, mod),
                             capture_output=True, text=True).stdout.strip()
        print(f"go: {pkg} depends on banned {p}\n{why}")
    return not bad, len(out)


def resolve(uri, current):
    if uri.startswith("dart:"):
        return None
    if uri.startswith("package:"):
        name, _, rest = uri[len("package:"):].partition("/")
        base = DART_PACKAGES.get(name)
        return os.path.join(ROOT, base, rest) if base else None
    return os.path.normpath(os.path.join(os.path.dirname(current), uri))


def check_dart():
    start = os.path.join(ROOT, DART_ENTRY)
    parent = {start: None}
    stack, bad = [start], []
    while stack:
        f = stack.pop()
        try:
            src = open(f, encoding="utf-8").read()
        except OSError:
            continue
        for uri in IMPORT_RE.findall(src):
            dep = resolve(uri, f)
            if not dep or dep in parent:
                continue
            parent[dep] = f
            rel = os.path.relpath(dep, ROOT).replace(os.sep, "/")
            pkg = uri[len("package:"):].split("/")[0] if uri.startswith("package:") else None
            if pkg in DART_BANNED_PACKAGES or DART_BANNED_PATHS.search(rel):
                bad.append(dep)
            stack.append(dep)
    for b in bad:
        chain, cur = [], b
        while cur:
            chain.append(os.path.relpath(cur, ROOT).replace(os.sep, "/"))
            cur = parent[cur]
        print("dart: banned import chain:\n  " + "\n  <- ".join(chain))
    return not bad, len(parent)


def main():
    ok_go, n_go = check_go()
    ok_dart, n_dart = check_dart()
    if not (ok_go and ok_dart):
        print("embassy import ban: FAILED")
        return 1
    print(f"embassy import ban: ok (go {n_go} packages, dart {n_dart} files)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
