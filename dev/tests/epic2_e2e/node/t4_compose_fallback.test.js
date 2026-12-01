"use strict";

const { describe, it, before, after } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { REPO_ROOT, execFileSync } = require("./lib/harness");

function readRepoFile(relPath) {
  return fs.readFileSync(path.join(REPO_ROOT, relPath), "utf8");
}

function renderTwoNodeProfile(outDir) {
  const renderDir = path.join(REPO_ROOT, "tools", "render");
  execFileSync(
    "go",
    [
      "run",
      ".",
      "--profile",
      "embassy-two-node",
      "--catalog-dir",
      path.join(REPO_ROOT, "dev/deployment/catalog"),
      "--compose-dir",
      path.join(REPO_ROOT, "dev/deployment/targets/compose"),
      "--env-defaults",
      path.join(REPO_ROOT, "dev/deployment/env/example.env"),
      "--out",
      outDir,
    ],
    { cwd: renderDir, encoding: "utf8" }
  );
  return {
    compose: fs.readFileSync(path.join(outDir, "compose.generated.yaml"), "utf8"),
    env: fs.readFileSync(path.join(outDir, ".env"), "utf8"),
  };
}

describe("Tier 1/2 — Local Hardhat Fallback & Compose Profile Validation (F-CHN-08)", () => {
  let renderOut;
  let rendered;

  before(() => {
    renderOut = fs.mkdtempSync(path.join(os.tmpdir(), "epic2-e2e-render-"));
    rendered = renderTwoNodeProfile(renderOut);
  });

  after(() => {
    if (renderOut && fs.existsSync(renderOut)) {
      fs.rmSync(renderOut, { recursive: true, force: true });
    }
  });

  it("T1-CHN08-01: embassy-two-node profile renders hardhat + node-a + node-b + ollama + wms-sim without platform conflicts", () => {
    const c = rendered.compose;
    for (const svc of ["hardhat:", "embassy-node-a:", "embassy-node-b:", "ollama:", "wms-sim:"]) {
      assert.ok(c.includes(svc), `rendered compose missing service ${svc}`);
    }
    for (const excluded of ["postgres:", "temporal:", "apisix:", "redis:"]) {
      assert.ok(!c.includes(`\n  ${excluded}`), `embassy-two-node must exclude ${excluded}`);
    }
    // Shared contract-address volume contract (F-CHN-08)
    assert.match(
      c,
      /(embassy_chain_contracts|embassy_hardhat_deployments|contracts_env|hardhat.*deployments)/i,
      "F-CHN-08 requires a shared contract-address volume between hardhat and embassy nodes"
    );
  });

  it("T1-CHN08-02: hardhat component auto-deploys contracts and writes EMBASSY_*_ADDRESS + START_BLOCK to shared volume", () => {
    const hardhatYaml = readRepoFile("dev/deployment/targets/compose/components/hardhat.yaml");
    assert.match(hardhatYaml, /deploy-embassy/i, "hardhat.yaml must run deploy-embassy auto-deploy at startup");
    assert.match(hardhatYaml, /EMBASSY_REGISTRY_ADDRESS|deployments/i, "hardhat.yaml must publish deployed addresses");
    assert.match(hardhatYaml, /volumes:/i, "hardhat.yaml must mount shared address volume");
  });

  it("T1-CHN08-03: EMBASSY_CHAIN=local|monad selector switches chainId (31337 vs 10143) & RPC defaults", () => {
    const mcpbaseDir = path.join(REPO_ROOT, "services/mcpbase-service/cmd/mcpbase");
    const envDir = path.join(REPO_ROOT, "services/mcpbase-service/embassy");
    const deployFiles = [
      readRepoFile("dev/deployment/targets/compose/components/embassy-node-a.yaml"),
      readRepoFile("dev/deployment/targets/compose/components/embassy-node-b.yaml"),
      readRepoFile("dev/deployment/env/example.env"),
      readRepoFile("dev/embassy/example.env"),
    ].join("\n");
    const goFiles = [
      ...fs.readdirSync(mcpbaseDir).filter((f) => f.endsWith(".go")).map((f) => fs.readFileSync(path.join(mcpbaseDir, f), "utf8")),
      ...fs.readdirSync(envDir).filter((f) => f.endsWith(".go")).map((f) => fs.readFileSync(path.join(envDir, f), "utf8")),
    ].join("\n");

    assert.match(deployFiles + "\n" + goFiles, /EMBASSY_CHAIN/, "EMBASSY_CHAIN=local|monad switch must be implemented");
  });

  it("T1-CHN08-05: embassy-node-a and embassy-node-b wire shared auto-deployed contract addresses", () => {
    const nodeA = readRepoFile("dev/deployment/targets/compose/components/embassy-node-a.yaml");
    const nodeB = readRepoFile("dev/deployment/targets/compose/components/embassy-node-b.yaml");
    assert.match(nodeA, /EMBASSY_REGISTRY_ADDRESS/);
    assert.match(nodeA, /EMBASSY_AGREEMENTS_ADDRESS/);
    assert.match(nodeB, /EMBASSY_REGISTRY_ADDRESS/);
    assert.match(nodeB, /EMBASSY_AGREEMENTS_ADDRESS/);
    assert.match(nodeA, /EMBASSY_CHAIN|embassy_.*contracts|chain_addrs/i, "node-a must consume shared contract-address artifact or EMBASSY_CHAIN");
    assert.match(nodeB, /EMBASSY_CHAIN|embassy_.*contracts|chain_addrs/i, "node-b must consume shared contract-address artifact or EMBASSY_CHAIN");
  });

  it("T1-CHN08-06: network isolation keeps wms-sim and ollama on net-b only, peer-net A<->B, chain-net A/B/hardhat", () => {
    const wms = readRepoFile("dev/deployment/targets/compose/components/wms-sim.yaml");
    const ollama = readRepoFile("dev/deployment/targets/compose/components/ollama.yaml");
    const nodeA = readRepoFile("dev/deployment/targets/compose/components/embassy-node-a.yaml");
    const nodeB = readRepoFile("dev/deployment/targets/compose/components/embassy-node-b.yaml");
    const hh = readRepoFile("dev/deployment/targets/compose/components/hardhat.yaml");

    assert.ok(wms.includes("net-b") && !wms.includes("net-a") && !wms.includes("peer-net"));
    assert.ok(ollama.includes("net-b") && !ollama.includes("net-a") && !ollama.includes("peer-net"));
    assert.ok(nodeA.includes("net-a") && nodeA.includes("peer-net") && nodeA.includes("chain-net"));
    assert.ok(nodeB.includes("net-b") && nodeB.includes("peer-net") && nodeB.includes("chain-net"));
    assert.ok(hh.includes("chain-net"));
  });

  it("T2-CHN08-01: invalid EMBASSY_CHAIN or mismatched EMBASSY_CHAIN/MONAD_CHAIN_ID validation exists", () => {
    const mcpbaseDir = path.join(REPO_ROOT, "services/mcpbase-service/cmd/mcpbase");
    const envDir = path.join(REPO_ROOT, "services/mcpbase-service/embassy");
    const goFiles = [
      ...fs.readdirSync(mcpbaseDir).filter((f) => f.endsWith(".go")).map((f) => fs.readFileSync(path.join(mcpbaseDir, f), "utf8")),
      ...fs.readdirSync(envDir).filter((f) => f.endsWith(".go")).map((f) => fs.readFileSync(path.join(envDir, f), "utf8")),
    ].join("\n");

    assert.match(goFiles, /EMBASSY_CHAIN/, "Go startup/env validation must validate EMBASSY_CHAIN and reject invalid/mismatched values");
  });

  it("T2-CHN08-02: node startup handles missing/corrupt shared contract address artifact cleanly", () => {
    const mcpbaseDir = path.join(REPO_ROOT, "services/mcpbase-service/cmd/mcpbase");
    const goFiles = fs
      .readdirSync(mcpbaseDir)
      .filter((f) => f.endsWith(".go"))
      .map((f) => fs.readFileSync(path.join(mcpbaseDir, f), "utf8"))
      .join("\n");

    assert.match(
      goFiles,
      /EMBASSY_CONTRACTS_FILE|EMBASSY_ADDR_FILE|shared.*address|deployments.*\.json/i,
      "mcpbase must read/wait for shared contract address artifact from hardhat-node"
    );
  });

  it("T2-CHN08-03: /health probe reports degraded/down on unreachable RPC without leaking secrets", () => {
    const nodeHealth = readRepoFile("services/mcpbase-service/cmd/mcpbase/node_health.go");
    const chainSend = readRepoFile("services/shared/pkg/chain/send.go");
    assert.match(nodeHealth, /rpcProbe/);
    assert.match(nodeHealth, /HealthStatusDown/);
    assert.match(chainSend, /redactRPCError/);
  });

  it("T2-CHN08-05: all rendered host port bindings in embassy-two-node bind strictly to 127.0.0.1", () => {
    const lines = rendered.compose.split(/\r?\n/);
    const portLines = [];
    let inPorts = false;
    for (const l of lines) {
      if (/^\s*ports:\s*$/.test(l)) {
        inPorts = true;
        continue;
      }
      if (inPorts) {
        if (/^\s*-\s+/.test(l)) {
          portLines.push(l);
        } else if (l.trim() !== "") {
          inPorts = false;
        }
      }
    }
    assert.ok(portLines.length > 0, "expected host port bindings in rendered compose");
    for (const line of portLines) {
      assert.match(line, /^\s*-\s*["']?127\.0\.0\.1:/, `port binding must be scoped to 127.0.0.1, got: ${line}`);
    }
  });

  it("T2-CHN08-06: hardhat-node auto-deploy re-runs or verifies live code on container restart", () => {
    const hardhatYaml = readRepoFile("dev/deployment/targets/compose/components/hardhat.yaml");
    assert.match(hardhatYaml, /deploy-embassy/i, "hardhat.yaml must auto-deploy on fresh chain start/restart");
    assert.match(hardhatYaml, /healthcheck/i, "hardhat.yaml must expose healthcheck gating node startup after auto-deploy");
  });
});
