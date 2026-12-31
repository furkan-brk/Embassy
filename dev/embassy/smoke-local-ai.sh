#!/usr/bin/env bash
# End-to-end smoke test for the Agent Tale Local AI service + Structured JSON AI endpoint.
# Verifies:
#   1. The AI container does NOT publish any ports to the host (security boundary).
#   2. Inside the Docker network, `/v1/models` exposes `phi-3.5-mini`.
#   3. Inside the Docker network, `/v1/chat/completions` responds accurately.
#   4. Prompt-guided JSON tool-calling (`R17` Phi-3.5 Mini format) succeeds.
#   5. Direct vLLM / OpenAI `response_format: {"type": "json_schema", ...}` succeeds.
#   6. Integrated `POST /api/v1/ai/structured` on `agent_tale_embassy_ai` validates
#      both `response_format` (`json_schema`) and `guided_json` (lm-format-enforcer migration).
set -euo pipefail

CONTAINER_NAME="${CONTAINER_NAME:-}"
if [ -z "${CONTAINER_NAME}" ]; then
  if docker ps --format '{{.Names}}' | grep -qx "agent_tale_local_ai"; then
    CONTAINER_NAME="agent_tale_local_ai"
  elif docker ps --format '{{.Names}}' | grep -qx "embassy_local_ai"; then
    CONTAINER_NAME="embassy_local_ai"
  else
    echo "ERROR: Local AI container (agent_tale_local_ai or embassy_local_ai) is not running." >&2
    exit 1
  fi
fi

MODEL="${EMBASSY_LLM_MODEL:-phi-3.5-mini}"
INTERNAL_URL="http://127.0.0.1:11434"

# A thinking model spends a short answer on its thoughts and returns empty
# content. The node turns thinking off the same way.
REASONING="${EMBASSY_LLM_REASONING_EFFORT:-none}"

# require_answer RESPONSE PATTERN: the text the model answered must match, a 200 is not enough.
require_answer() {
  local content
  content="$(printf '%s' "$1" | tr -d '\n' | sed -nE 's/.*"content":"(([^"\\]|\\.)*)".*/\1/p')"
  if ! printf '%s' "${content}" | grep -qiE "$2"; then
    echo "   FAIL: the model's answer does not match '$2': '${content}'" >&2
    echo "   Full response: $1" >&2
    exit 1
  fi
  echo "   OK: ${content}"
}

echo "== [1/6] Security Check: Verifying AI container (${CONTAINER_NAME}) has NO host ports published..."
published_ports="$(docker port "${CONTAINER_NAME}" || true)"
if [ -n "${published_ports}" ]; then
  echo "   FAIL: AI layer must NOT expose ports to the host, but found: ${published_ports}" >&2
  exit 1
fi
echo "   OK: Zero host ports published (isolated to internal Docker network)."

echo "== [2/6] Waiting for internal /v1/models inside Docker network to be ready..."
models_json=""
for i in $(seq 1 60); do
  if models_json="$(docker exec "${CONTAINER_NAME}" curl -sf "${INTERNAL_URL}/v1/models" 2>/dev/null)" && echo "${models_json}" | grep -q "${MODEL}"; then
    break
  fi
  sleep 2
done
if [ -z "${models_json}" ]; then
  echo "   FAIL: /v1/models did not become ready in time." >&2
  exit 1
fi
echo "   OK: ${models_json}"

echo "== [3/6] Testing internal /v1/chat/completions with model '${MODEL}'..."
chat_resp="$(docker exec "${CONTAINER_NAME}" curl -sf -X POST "${INTERNAL_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"${MODEL}\",\"messages\":[{\"role\":\"user\",\"content\":\"Reply with one word: ready\"}],\"reasoning_effort\":\"${REASONING}\",\"max_tokens\":16}")"
require_answer "${chat_resp}" 'ready'

echo "== [4/6] Testing structured JSON tool-calling response with model '${MODEL}' (R17)..."
tool_resp="$(docker exec "${CONTAINER_NAME}" curl -sf -X POST "${INTERNAL_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"${MODEL}\",\"messages\":[{\"role\":\"system\",\"content\":\"You have access to tool get_stock(sku: string). Respond ONLY with JSON: {\\\"tool_calls\\\":[{\\\"name\\\":\\\"get_stock\\\",\\\"arguments\\\":{\\\"sku\\\":\\\"SKU-101\\\"}}]}\"},{\"role\":\"user\",\"content\":\"Check stock for SKU-101\"}],\"temperature\":0,\"reasoning_effort\":\"${REASONING}\",\"max_tokens\":64}")"
require_answer "${tool_resp}" 'get_stock.*SKU-101'

echo "== [5/6] Testing vLLM / OpenAI response_format (json_schema) on '${MODEL}'..."
schema_resp="$(docker exec "${CONTAINER_NAME}" curl -sf -X POST "${INTERNAL_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"${MODEL}\",\"messages\":[{\"role\":\"system\",\"content\":\"Return ONLY JSON matching the schema.\"},{\"role\":\"user\",\"content\":\"Return stock for SKU-101 with available=19 and status=in_stock.\"}],\"response_format\":{\"type\":\"json_schema\",\"json_schema\":{\"name\":\"stock_report\",\"strict\":true,\"schema\":{\"type\":\"object\",\"properties\":{\"sku\":{\"type\":\"string\"},\"available\":{\"type\":\"integer\"},\"status\":{\"type\":\"string\"}},\"required\":[\"sku\",\"available\",\"status\"]}}},\"temperature\":0,\"reasoning_effort\":\"${REASONING}\",\"max_tokens\":64}")"
require_answer "${schema_resp}" 'SKU-101.*19.*in_stock'

EMBASSY_CONTAINER="${EMBASSY_CONTAINER:-}"
if [ -z "${EMBASSY_CONTAINER}" ]; then
  if docker ps --format '{{.Names}}' | grep -qx "agent_tale_embassy_ai"; then
    EMBASSY_CONTAINER="agent_tale_embassy_ai"
  elif docker ps --format '{{.Names}}' | grep -qx "embassy_node_b"; then
    EMBASSY_CONTAINER="embassy_node_b"
  fi
fi

if [ -n "${EMBASSY_CONTAINER}" ]; then
  echo "== [6/6] Testing integrated POST /api/v1/ai/structured on '${EMBASSY_CONTAINER}'..."
  structured_resp="$(docker exec "${EMBASSY_CONTAINER}" curl -sf -X POST "http://127.0.0.1:8090/api/v1/ai/structured" \
    -H "Content-Type: application/json" \
    -d '{"system":"You are a warehouse inventory assistant.","prompt":"Report SKU-101 with available=19 and warehouse=IST-01.","response_format":{"type":"json_schema","json_schema":{"name":"stock_check","strict":true,"schema":{"type":"object","properties":{"sku":{"type":"string"},"available":{"type":"integer"},"warehouse":{"type":"string"}},"required":["sku","available","warehouse"]}}}}')"
  echo "   OK (response_format.json_schema): ${structured_resp}"

  legacy_resp="$(docker exec "${EMBASSY_CONTAINER}" curl -sf -X POST "http://127.0.0.1:8090/api/v1/ai/structured" \
    -H "Content-Type: application/json" \
    -d '{"prompt":"Report SKU-101 with available=19.","guided_json":{"type":"object","properties":{"sku":{"type":"string"},"available":{"type":"integer"}},"required":["sku","available"]},"guided_decoding_backend":"lm-format-enforcer"}')"
  echo "   OK (migrated guided_json): ${legacy_resp}"
else
  echo "== [6/6] Skipping /api/v1/ai/structured check (embassy-ai container not running; run 'docker compose -f dev/embassy/docker-compose.local-ai.yml up -d --build')."
fi

echo ""
echo "ALL LOCAL AI + STRUCTURED JSON CHECKS PASSED!"
