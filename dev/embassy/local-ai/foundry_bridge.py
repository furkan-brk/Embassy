#!/usr/bin/env python3
"""
Lightweight Docker-to-Host bridge for Microsoft Foundry Local (phi-3.5-mini).

Listens on 0.0.0.0:11434 inside the Docker network (so containers on internal
networks such as `net-b` can reach `http://ollama:11434/v1`) and forwards
OpenAI-compatible requests (`/v1/models`, `/v1/chat/completions`) and health
probes (`/health`, `/api/tags`) to the host's Microsoft Foundry Local daemon
(`FOUNDRY_HOST_URL`, default `http://host.docker.internal:5272`).
"""

import json
import os
import sys
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

FOUNDRY_HOST_URL = os.environ.get("FOUNDRY_HOST_URL", "http://host.docker.internal:5272").rstrip("/")
DEFAULT_ALIAS = os.environ.get("EMBASSY_LLM_MODEL", "phi-3.5-mini")
LISTEN_PORT = int(os.environ.get("PORT", "11434"))


def resolve_foundry_model(requested_model: str) -> str:
    """Resolve friendly model names (phi-3.5-mini, phi3.5, llama3.1:8b) to the
    cached/loaded Microsoft Foundry Local model ID."""
    try:
        req = urllib.request.Request(f"{FOUNDRY_HOST_URL}/v1/models", method="GET")
        with urllib.request.urlopen(req, timeout=5) as resp:
            payload = json.loads(resp.read().decode("utf-8"))
        data = payload.get("data", [])
        if not data:
            return requested_model or DEFAULT_ALIAS
        req_lower = (requested_model or "").strip().lower().replace("phi3.5", "phi-3.5")
        for item in data:
            mid = item.get("id", "")
            parent = item.get("parent", "")
            if mid.lower() == req_lower or parent.lower() == req_lower:
                return mid
            if req_lower and (mid.lower().startswith(req_lower) or parent.lower().startswith(req_lower)):
                return mid
        # Fallback to first available local model (e.g. phi-3.5-mini-instruct-trtrtx-gpu)
        return data[0].get("id", requested_model or DEFAULT_ALIAS)
    except Exception:
        return requested_model or DEFAULT_ALIAS


class BridgeHandler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        sys.stderr.write("[foundry-bridge] " + (fmt % args) + "\n")

    def _send_json(self, status: int, obj: dict):
        raw = json.dumps(obj).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self):
        if self.path in ("/", "/health", "/api/version"):
            self._send_json(200, {
                "status": "ok",
                "mode": "foundry-host",
                "upstream": FOUNDRY_HOST_URL,
                "default_model": DEFAULT_ALIAS,
            })
            return

        if self.path == "/api/tags":
            model_id = resolve_foundry_model(DEFAULT_ALIAS)
            self._send_json(200, {
                "models": [
                    {"name": DEFAULT_ALIAS, "model": model_id},
                    {"name": "phi3.5:latest", "model": model_id},
                ]
            })
            return

        target = f"{FOUNDRY_HOST_URL}{self.path}"
        try:
            req = urllib.request.Request(target, method="GET")
            with urllib.request.urlopen(req, timeout=15) as resp:
                body = resp.read()
                self.send_response(resp.status)
                self.send_header("Content-Type", resp.headers.get("Content-Type", "application/json"))
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)
        except urllib.error.HTTPError as e:
            err_body = e.read()
            self.send_response(e.code)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(err_body)))
            self.end_headers()
            self.wfile.write(err_body)
        except Exception as e:
            self._send_json(503, {"error": {"message": f"Foundry host unreachable at {FOUNDRY_HOST_URL}: {e}"}})

    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        raw_body = self.rfile.read(length) if length > 0 else b"{}"

        is_structured = False
        if self.path == "/v1/chat/completions":
            try:
                payload = json.loads(raw_body.decode("utf-8"))
                payload["model"] = resolve_foundry_model(payload.get("model", DEFAULT_ALIAS))
                # Migrate legacy lm-format-enforcer guided_json -> response_format.json_schema
                payload.pop("guided_decoding_backend", None)
                guided_json = payload.pop("guided_json", None)
                structured_outputs = payload.pop("structured_outputs", None)
                rf = payload.get("response_format")

                schema_obj = None
                if isinstance(rf, dict):
                    if rf.get("type") in ("json_schema", "json_object"):
                        is_structured = True
                    js = rf.get("json_schema") or {}
                    schema_obj = js.get("schema")
                if schema_obj is None and isinstance(structured_outputs, dict) and structured_outputs.get("json"):
                    schema_obj = structured_outputs.get("json")
                    is_structured = True
                if schema_obj is None and guided_json is not None:
                    schema_obj = guided_json if isinstance(guided_json, dict) else json.loads(str(guided_json))
                    is_structured = True

                if is_structured:
                    supp = "CRITICAL OUTPUT REQUIREMENT: Respond with ONLY a single valid JSON object. Do NOT include markdown fences or explanations."
                    if schema_obj is not None:
                        supp += "\nJSON_SCHEMA:\n" + json.dumps(schema_obj)
                    msgs = payload.get("messages") or []
                    if msgs and msgs[0].get("role") == "system":
                        if "CRITICAL OUTPUT REQUIREMENT:" not in (msgs[0].get("content") or ""):
                            msgs[0]["content"] = (msgs[0].get("content") or "") + "\n\n" + supp
                    else:
                        msgs.insert(0, {"role": "system", "content": supp})
                    payload["messages"] = msgs

                raw_body = json.dumps(payload).encode("utf-8")
            except Exception:
                pass

        target = f"{FOUNDRY_HOST_URL}{self.path}"
        try:
            req = urllib.request.Request(
                target,
                data=raw_body,
                headers={"Content-Type": "application/json"},
                method="POST",
            )
            with urllib.request.urlopen(req, timeout=120) as resp:
                body = resp.read()
                if is_structured:
                    try:
                        parsed = json.loads(body.decode("utf-8"))
                        for ch in parsed.get("choices", []):
                            msg = ch.get("message") or {}
                            txt = (msg.get("content") or "").strip()
                            if txt.startswith("```"):
                                lines = txt.splitlines()
                                if lines and lines[0].startswith("```"):
                                    lines = lines[1:]
                                if lines and lines[-1].strip().startswith("```"):
                                    lines = lines[:-1]
                                msg["content"] = "\n".join(lines).strip()
                        body = json.dumps(parsed).encode("utf-8")
                    except Exception:
                        pass
                self.send_response(resp.status)
                self.send_header("Content-Type", resp.headers.get("Content-Type", "application/json"))
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)
        except urllib.error.HTTPError as e:
            err_body = e.read()
            self.send_response(e.code)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(err_body)))
            self.end_headers()
            self.wfile.write(err_body)
        except Exception as e:
            self._send_json(503, {"error": {"message": f"Foundry host request failed: {e}"}})


if __name__ == "__main__":
    # One thread per request: a long model call must not block /v1/models
    # health checks or a second caller.
    server = ThreadingHTTPServer(("0.0.0.0", LISTEN_PORT), BridgeHandler)
    server.daemon_threads = True
    sys.stderr.write(f"[foundry-bridge] Listening on 0.0.0.0:{LISTEN_PORT} -> {FOUNDRY_HOST_URL}\n")
    server.serve_forever()
