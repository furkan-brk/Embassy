#!/usr/bin/env python3
"""Post-process an Embassy Flutter web build for strict CSP + immutable caching (F-UI-19).

What it does:
  1. Verifies index.html contains zero executable inline <script> tags (so
     `script-src 'self' 'wasm-unsafe-eval'` works without `'unsafe-inline'`).
  2. Verifies local CanvasKit is bundled (`canvaskit/canvaskit.wasm`) and
     `"useLocalCanvasKit":true` is set in `flutter_bootstrap.js` (so CanvasKit
     is never fetched from gstatic.com).
  3. Content-hashes entry JS files (`main.dart.js` and its deferred
     `.part.js` chunks, `wallet_bridge.js`, `push_bridge.js`, and
     `flutter_bootstrap.js`) into `<name>.<sha256_12>.<ext>` and rewrites their
     references in `flutter_bootstrap.*.js` and `index.html`, enabling
     `Cache-Control: public, max-age=31536000, immutable` on the node server.
"""
from __future__ import annotations

import hashlib
import json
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


def use_local_default_font(build_dir: Path) -> None:
    """CanvasKit downloads Roboto on startup unless the manifest defines it."""
    manifest = build_dir / "assets" / "FontManifest.json"
    fonts = json.loads(manifest.read_text(encoding="utf-8"))
    if any(entry["family"] == "Roboto" for entry in fonts):
        return
    family = "packages/agent_tale_embassy_ui/Hanken"
    assets = next((entry["fonts"] for entry in fonts if entry["family"] == family), None)
    if not assets or not all((manifest.parent / f["asset"]).is_file() for f in assets):
        raise RuntimeError(f"missing local font {family}")
    fonts.append({"family": "Roboto", "fonts": assets})
    manifest.write_text(json.dumps(fonts, separators=(",", ":")), encoding="utf-8")


def fingerprint_build(build_dir: Path, google_login: bool = False) -> dict[str, str]:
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
    use_local_default_font(build_dir)

    renames: dict[str, str] = {}

    # 1. Fingerprint main.dart.js. dart2js writes the names of the deferred
    #    chunks into it, so those are renamed (and rewritten) first.
    bootstrap_path = build_dir / "flutter_bootstrap.js"
    bootstrap = bootstrap_path.read_text(encoding="utf-8") if bootstrap_path.is_file() else ""

    main_path = build_dir / "main.dart.js"
    if main_path.is_file():
        main_js = main_path.read_text(encoding="utf-8")
        has_google = "accounts.google.com/gsi/client" in main_js
        if google_login and not has_google:
            raise RuntimeError("--google-login: the build has no Google sign-in; pass GOOGLE_CLIENT_ID")
        if has_google and not google_login:
            raise RuntimeError(
                "CSP check failed: Google Identity loader in wallet-only node. "
                "Check the web plugin registrant and rebuild from a clean Flutter cache."
            )
        for part in sorted(build_dir.glob("main.dart.js_*.part.js")):
            if f'"{part.name}"' not in main_js:
                raise RuntimeError(f"main.dart.js does not name its chunk {part.name}")
            renames[part.name] = rename_hashed(build_dir, part.name)
            main_js = main_js.replace(f'"{part.name}"', f'"{renames[part.name]}"')
        main_path.write_bytes(main_js.encode("utf-8"))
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
        # Flutter uses the manifest digest to invalidate the previous offline copy.
        manifest = build_dir / "assets" / "FontManifest.json"
        digest = hashlib.md5(manifest.read_bytes()).hexdigest()
        sw = re.sub(
            r'("assets/FontManifest\.json"\s*:\s*")[a-f0-9]+(")',
            lambda m: m[1] + digest + m[2],
            sw,
        )
        for old_name, new_name in renames.items():
            sw = sw.replace(f'"{old_name}"', f'"{new_name}"')
        sw_path.write_text(sw, encoding="utf-8")

    return renames


def main(argv: list[str]) -> int:
    google_login = "--google-login" in argv
    argv = [a for a in argv if a != "--google-login"]
    if len(argv) != 2:
        print(f"usage: {argv[0]} [--google-login] <flutter-web-build-dir>", file=sys.stderr)
        return 2
    build_dir = Path(argv[1]).resolve()
    renames = fingerprint_build(build_dir, google_login)
    for src, dst in sorted(renames.items()):
        print(f"fingerprinted {src} -> {dst}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
