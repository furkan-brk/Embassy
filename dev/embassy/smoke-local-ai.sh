#!/usr/bin/env bash
# End-to-end smoke test for the Agent Tale Embassy Local AI + Two-Node Docker stack.
# Works identically in GitHub Codespaces (containerized Ollama phi3.5) and on a
# local machine with Microsoft Foundry Local (phi-3.5-mini).
set -euo pipefail

AI_URL="${AI_URL:-http://127.0.0.1:11434}"
NODE_B_URL="${NODE_B_URL:-http://127.0.0.1:8090}"
NODE_A_URL="${NODE_A_URL:-http://127.0.0.1:8091}"
MODEL="${EMBASSY_LLM_MODEL:-phi-3.5-mini}"

echo "== 1. Checking Local AI service models (${AI_URL}/v1/models)"
models_json="$(curl -sf "${AI_URL}/v1/models")"
echo "   ok: ${models_json}"

echo "== 2. Testing OpenAI-compatible chat completion with model '${MODEL}'"
chat_resp="$(curl -sf -X POST "${AI_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"${MODEL}\",\"messages\":[{\"role\":\"user\",\"content\":\"Reply with one word: ready\"}],\"max_tokens\":16}")"
echo "   ok: ${chat_resp}"

echo "== 3. Checking Provider Embassy Node B health (${NODE_B_URL}/health)"
node_b_health="$(curl -sf "${NODE_B_URL}/health")"
echo "   ok: ${node_b_health}"

echo "== 4. Checking Provider Embassy Node B MCP tools/list (${NODE_B_URL}/mcp)"
tools_resp="$(curl -sf -X POST "${NODE_B_URL}/mcp" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}')"
echo "   ok: ${tools_resp}"

echo "== 5. Calling WMS get_stock via Embassy Node B MCP (${NODE_B_URL}/mcp)"
call_resp="$(curl -sf -X POST "${NODE_B_URL}/mcp" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_stock","arguments":{"sku":"SKU-101"}}}')"
echo "   ok: ${call_resp}"

echo "== 6. Checking Requester Embassy Node A health (${NODE_A_URL}/health)"
node_a_health="$(curl -sf "${NODE_A_URL}/health")"
echo "   ok: ${node_a_health}"

echo ""
echo "ALL EMBASSY LOCAL AI & DOCKER SMOKE CHECKS PASSED!"
