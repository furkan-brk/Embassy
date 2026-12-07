#!/usr/bin/env bash
set -euo pipefail

MODE="${LOCAL_AI_MODE:-auto}"
FOUNDRY_URL="${FOUNDRY_HOST_URL%/}"
TARGET_ALIAS="${EMBASSY_LLM_MODEL:-phi-3.5-mini}"
PULL_MODEL="${OLLAMA_PULL_MODEL:-qwen2.5:1.5b}"

echo "[embassy-local-ai] mode=${MODE} target_alias=${TARGET_ALIAS} pull_model=${PULL_MODEL}"

check_foundry_host() {
    curl -sf --max-time 3 "${FOUNDRY_URL}/v1/models" >/dev/null 2>&1
}

if [ "${MODE}" = "foundry-host" ]; then
    echo "[embassy-local-ai] Starting in Microsoft Foundry Local host-bridge mode -> ${FOUNDRY_URL}"
    exec python3 /usr/local/bin/foundry_bridge.py
fi

if [ "${MODE}" = "auto" ] && check_foundry_host; then
    echo "[embassy-local-ai] Detected running Microsoft Foundry Local on host (${FOUNDRY_URL})!"
    echo "[embassy-local-ai] Using host Phi-3.5-mini without re-downloading model weights."
    exec python3 /usr/local/bin/foundry_bridge.py
fi

echo "[embassy-local-ai] Starting containerized Ollama runtime on :11434..."
ollama serve &
OLLAMA_PID=$!

echo "[embassy-local-ai] Waiting for Ollama API to become ready..."
for i in $(seq 1 60); do
    if curl -sf http://127.0.0.1:11434/api/tags >/dev/null 2>&1; then
        break
    fi
    sleep 1
done

tagged_model() {
    case "$1" in
        *:*) printf '%s' "$1" ;;
        *) printf '%s:latest' "$1" ;;
    esac
}

if ! ollama list | awk 'NR>1 {print $1}' | grep -Fxq "$(tagged_model "$PULL_MODEL")"; then
    echo "[embassy-local-ai] Pulling local model '${PULL_MODEL}'..."
    ollama pull "${PULL_MODEL}"
else
    echo "[embassy-local-ai] Model '${PULL_MODEL}' already cached in volume."
fi

# Tool-capable Ollama models keep their own multi-turn chat templates. The
# Phi wrapper is only for an explicit Phi-3.5 selection, which lacks that path.
if [ "${PULL_MODEL%%:*}" != "phi3.5" ]; then
    if [ "$(tagged_model "$PULL_MODEL")" != "$(tagged_model "$TARGET_ALIAS")" ]; then
        ollama cp "$PULL_MODEL" "$TARGET_ALIAS"
    fi
    echo "[embassy-local-ai] Ready! Serving '${TARGET_ALIAS}' at http://0.0.0.0:11434/v1"
    wait "$OLLAMA_PID"
    exit 0
fi

# Build a tool-enabled Modelfile wrapper around phi3.5 so Ollama's /v1/chat/completions
# accepts the OpenAI `tools` array on `phi-3.5-mini` without returning HTTP 400.
cat >/tmp/Modelfile.phi <<EOF
FROM ${PULL_MODEL}
TEMPLATE """{{ if .System }}<|system|>
{{ .System }}{{ if .Tools }}

You may call tools by responding ONLY with JSON: {"tool_calls":[{"name":"<tool_name>","arguments":{...}}]}
Available tools:
{{ .Tools }}{{ end }}<|end|>
{{ else if .Tools }}<|system|>
You may call tools by responding ONLY with JSON: {"tool_calls":[{"name":"<tool_name>","arguments":{...}}]}
Available tools:
{{ .Tools }}<|end|>
{{ end }}{{ if .Prompt }}<|user|>
{{ .Prompt }}<|end|>
{{ end }}<|assistant|>
{{ .Response }}<|end|>
"""
EOF

echo "[embassy-local-ai] Registering tool-enabled model '${TARGET_ALIAS}' -> '${PULL_MODEL}'"
ollama create "${TARGET_ALIAS}" -f /tmp/Modelfile.phi || ollama cp "${PULL_MODEL}" "${TARGET_ALIAS}" || true
if [ "${TARGET_ALIAS}" != "phi-3.5-mini" ]; then
    ollama create "phi-3.5-mini" -f /tmp/Modelfile.phi || ollama cp "${PULL_MODEL}" "phi-3.5-mini" || true
fi

echo "[embassy-local-ai] Ready! Serving '${TARGET_ALIAS}' at http://0.0.0.0:11434/v1"
wait "${OLLAMA_PID}"
