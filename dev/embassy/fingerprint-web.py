#!/usr/bin/env python3
"""Post-process an Embassy Flutter web build for strict CSP + immutable caching (F-UI-19).

What it does:
  1. Verifies index.html contains zero executable inline <script> tags (so
     `script-src 'self' 'wasm-unsafe-eval'` works without `'unsafe-inline'`).
  2. Verifies local CanvasKit is bundled (`canvaskit/canvaskit.wasm`) and
     `"useLocalCanvasKit":true` is set in `flutter_bootstrap.js` (so CanvasKit
     is never fetched from gstatic.com).
  3. Content-hashes entry JS files (`main.dart.js` when no deferred `.part.js`
     chunks exist, `wallet_bridge.js`, `push_bridge.js`, and
     `flutter_bootstrap.js`) into `<name>.<sha256_12>.<ext>` and rewrites their
     references in `flutter_bootstrap.*.js` and `index.html`, enabling
     `Cache-Control: public, max-age=31536000, immutable` on the node server.
"""
from __future__ import annotations

import hashlib
import os
import re
import sys
from pathlib import Path

INLINE_EXEC_SCRIPT_RE = re.compile(
    r"<script(?P<attrs>[^>]*)>(?P<body>.*?)</script>",
    re.IGNORECASE | re.DOTALL,
)
SRC_ATTR_RE = re.compile(r"\bsrc\s*=", re.IGNORECASE)
TYPE_ATTR_RE = re.compile(r"""\btype\s*=\s*["']?([^"'\s>]+)""", re.IGNORECASE)


def sha256_12(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()[:12]


def check_no_inline_scripts(html: str) -> None:
    for m in INLINE_EXEC_SCRIPT_RE.finditer(html):
        attrs = m.group("attrs") or ""
        body = (m.group("body") or "").strip()
        if SRC_ATTR_RE.search(attrs) or not body:
            continue
        tm = TYPE_ATTR_RE.search(attrs)
        script_type = tm.group(1).lower() if tm else ""
        if script_type in ("application/ld+json", "application/json"):
            continue
        raise RuntimeError(
            "CSP check failed: index.html contains an executable inline <script> block"
        )


def rename_hashed(build_dir: Path, filename: str, stem_split: str = ".") -> str:
    src = build_dir / filename
    if not src.is_file():
        return filename
    digest = sha256_12(src)
    if filename == "main.dart.js":
        hashed = f"main.{digest}.dart.js"
    else:
        base, ext = os.path.splitext(filename)
        hashed = f"{base}.{digest}{ext}"
    dst = build_dir / hashed
    if dst != src:
        src.replace(dst)
    return hashed


def fingerprint_build(build_dir: Path) -> dict[str, str]:
    index_path = build_dir / "index.html"
    if not index_path.is_file():
        raise RuntimeError(f"missing {index_path}")

    canvaskit_wasm = build_dir / "canvaskit" / "canvaskit.wasm"
    if not canvaskit_wasm.is_file():
        raise RuntimeError(
            f"missing local CanvasKit binary {canvaskit_wasm} — build with --no-web-resources-cdn"
        )

    html = index_path.read_text(encoding="utf-8")
    check_no_inline_scripts(html)

    renames: dict[str, str] = {}

    # 1. Fingerprint main.dart.js when the compiled bundle does not reference
    #    deferred .part.js chunks (dart2js hardcodes the main.dart.js prefix
    #    for deferred library URIs).
    bootstrap_path = build_dir / "flutter_bootstrap.js"
    bootstrap = bootstrap_path.read_text(encoding="utf-8") if bootstrap_path.is_file() else ""

    main_path = build_dir / "main.dart.js"
    if main_path.is_file():
        main_uses_parts = ".part.js" in main_path.read_text(encoding="utf-8", errors="ignore")
        if not main_uses_parts:
            hashed_main = rename_hashed(build_dir, "main.dart.js")
            renames["main.dart.js"] = hashed_main
            if bootstrap:
                bootstrap = bootstrap.replace('"main.dart.js"', f'"{hashed_main}"')

    # 2. Ensure local CanvasKit flag is enabled in flutter_bootstrap.js.
    if bootstrap:
        if '"useLocalCanvasKit":true' not in bootstrap and '"useLocalCanvasKit": true' not in bootstrap:
            if '"builds":[' in bootstrap:
                bootstrap = bootstrap.replace(
                    '"builds":[', '"useLocalCanvasKit":true,"builds":[', 1
                )
            else:
                raise RuntimeError(
                    "flutter_bootstrap.js missing useLocalCanvasKit:true — build with --no-web-resources-cdn"
                )
        bootstrap_path.write_text(bootstrap, encoding="utf-8")

    # 3. Fingerprint entry scripts referenced by index.html.
    for entry in ("wallet_bridge.js", "push_bridge.js", "flutter_bootstrap.js"):
        if (build_dir / entry).is_file():
            hashed = rename_hashed(build_dir, entry)
            renames[entry] = hashed
            html = html.replace(f'src="{entry}"', f'src="{hashed}"')
            html = html.replace(f"src='{entry}'", f"src='{hashed}'")

    index_path.write_text(html, encoding="utf-8")

    # 4. Keep flutter_service_worker.js CORE / RESOURCES aligned with hashed names.
    sw_path = build_dir / "flutter_service_worker.js"
    if sw_path.is_file() and renames:
        sw = sw_path.read_text(encoding="utf-8")
        for old_name, new_name in renames.items():
            sw = sw.replace(f'"{old_name}"', f'"{new_name}"')
        sw_path.write_text(sw, encoding="utf-8")

    return renames


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print(f"usage: {argv[0]} <flutter-web-build-dir>", file=sys.stderr)
        return 2
    build_dir = Path(argv[1]).resolve()
    renames = fingerprint_build(build_dir)
    for src, dst in sorted(renames.items()):
        print(f"fingerprinted {src} -> {dst}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
