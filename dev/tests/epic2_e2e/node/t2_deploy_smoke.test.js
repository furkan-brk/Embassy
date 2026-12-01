"use strict";

const { describe, it, before, after } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const {
  REPO_ROOT,
  CONTRACTS_DIR,
  ethers,
  FAR,
  h,
  hardhatWallet,
  getProvider,
  ensureRpcReady,
  deployFreshEmbassyStack,
  ownerFor,
  officerFor,
  AGREEMENT_TYPES,
  agreementsDomain,
  signFreeze,
  signSetOfficer,
  registerNode,
  addOfficer,
  scopeHash,
  expectCustomError,
  fundFreshWallet,
  latestTimestamp,
  execFileSync,
} = require("./lib/harness");

function createIsolatedDeployWorkspace(rpcURL, accountKeys) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "epic2-e2e-deploy-"));
  fs.mkdirSync(path.join(tmp, "scripts"), { recursive: true });
  fs.mkdirSync(path.join(tmp, "test", "helpers"), { recursive: true });
  fs.copyFileSync(
    path.join(CONTRACTS_DIR, "scripts", "deploy-embassy.js"),
    path.join(tmp, "scripts", "deploy-embassy.js")
  );
  fs.copyFileSync(
    path.join(CONTRACTS_DIR, "scripts", "smoke-embassy.js"),
    path.join(tmp, "scripts", "smoke-embassy.js")
  );
  fs.copyFileSync(
    path.join(CONTRACTS_DIR, "test", "helpers", "embassy.js"),
    path.join(tmp, "test", "helpers", "embassy.js")
  );
  fs.symlinkSync(
    path.join(CONTRACTS_DIR, "node_modules"),
    path.join(tmp, "node_modules"),
    process.platform === "win32" ? "junction" : "dir"
  );
  fs.symlinkSync(
    path.join(CONTRACTS_DIR, "artifacts"),
    path.join(tmp, "artifacts"),
    process.platform === "win32" ? "junction" : "dir"
  );
  fs.symlinkSync(
    path.join(CONTRACTS_DIR, "cache"),
    path.join(tmp, "cache"),
    process.platform === "win32" ? "junction" : "dir"
  );
  fs.symlinkSync(
    path.join(CONTRACTS_DIR, "contracts"),
    path.join(tmp, "contracts"),
    process.platform === "win32" ? "junction" : "dir"
  );

  const cfg = `
require("@nomicfoundation/hardhat-toolbox");
const DEPLOYER_KEY = process.env.DEPLOYER_PRIVATE_KEY;
module.exports = {
  solidity: {
    version: "0.8.24",
    settings: { optimizer: { enabled: true, runs: 200 }, evmVersion: "cancun" },
  },
  networks: {
    localhost: {
      url: ${JSON.stringify(rpcURL)},
      chainId: 31337,
      accounts: DEPLOYER_KEY ? [DEPLOYER_KEY] : ${JSON.stringify(accountKeys)},
    },
  },
};
`;
  fs.writeFileSync(path.join(tmp, "hardhat.config.cjs"), cfg);
  return tmp;
}

function cleanupIsolatedWorkspace(tmp) {
  if (!tmp || !fs.existsSync(tmp)) return;
  for (const link of ["node_modules", "artifacts", "cache", "contracts"]) {
    const p = path.join(tmp, link);
    if (fs.existsSync(p)) {
      fs.rmSync(p, { recursive: true, force: true });
    }
  }
  fs.rmSync(tmp, { recursive: true, force: true });
}

function runHardhatScript(cwd, scriptRel, networkArgs = [], extraEnv = {}) {
  const cli = path.join(CONTRACTS_DIR, "node_modules", "hardhat", "internal", "cli", "cli.js");
  const args = [cli, "run", "--no-compile"];
  if (fs.existsSync(path.join(cwd, "hardhat.config.cjs"))) {
    args.push("--config", path.join(cwd, "hardhat.config.cjs"));
  }
  args.push(scriptRel, ...networkArgs);
  const env = { ...process.env, ...extraEnv };
  if (!("DEPLOYER_PRIVATE_KEY" in extraEnv)) delete env.DEPLOYER_PRIVATE_KEY;
  if (!("SMOKE_SECOND_PRIVATE_KEY" in extraEnv)) delete env.SMOKE_SECOND_PRIVATE_KEY;
  if (!("EMBASSY_REGISTRY_ADDRESS" in extraEnv)) delete env.EMBASSY_REGISTRY_ADDRESS;
  if (!("EMBASSY_JOBS_ADDRESS" in extraEnv)) delete env.EMBASSY_JOBS_ADDRESS;
  if (!("EMBASSY_AGREEMENTS_ADDRESS" in extraEnv)) delete env.EMBASSY_AGREEMENTS_ADDRESS;

  return execFileSync(process.execPath, args, {
    cwd,
    env,
    encoding: "utf8",
  });
}

describe("Tier 1/2/3 — Deploy, Smoke & Cross-Contract Pairwise (F-CHN-06, T3-PAIR-01/02/11)", () => {
  let provider;
  let rpcURL;
  let deployer;
  let acct9;
  let acct10;
  let isoTmp;

  before(async () => {
    rpcURL = process.env.E2E_RPC_URL || process.env.EMBASSY_HARDHAT_RPC || "http://127.0.0.1:18545";
    provider = getProvider();
    await ensureRpcReady(provider);
    deployer = hardhatWallet(9, provider);
    acct9 = hardhatWallet(9);
    acct10 = hardhatWallet(10);
    isoTmp = createIsolatedDeployWorkspace(rpcURL, [acct9.privateKey, acct10.privateKey]);
  });

  after(() => {
    cleanupIsolatedWorkspace(isoTmp);
  });

  // ── F-CHN-06 Tier 1 ────────────────────────────────────────────────────────

  it("T1-CHN06-01 & T1-CHN06-02 & T1-CHN06-03 & T1-CHN06-04 & T3-PAIR-11: deploy-embassy.js -> artifacts -> on-chain domains -> smoke-embassy.js", async () => {
    const deployOut = runHardhatScript(isoTmp, "scripts/deploy-embassy.js", ["--network", "localhost"]);
    assert.match(deployOut, /EMBASSY_REGISTRY_ADDRESS=0x[0-9a-fA-F]{40}/);
    assert.match(deployOut, /EMBASSY_JOBS_ADDRESS=0x[0-9a-fA-F]{40}/);
    assert.match(deployOut, /EMBASSY_AGREEMENTS_ADDRESS=0x[0-9a-fA-F]{40}/);
    assert.match(deployOut, /EMBASSY_LISTENER_START_BLOCK=\d+/);

    // T1-CHN06-02: JSON artifacts valid
    const depFile = path.join(isoTmp, "deployments", "localhost.json");
    const legacyFile = path.join(isoTmp, "deployments.localhost.json");
    assert.ok(fs.existsSync(depFile));
    assert.ok(fs.existsSync(legacyFile));

    const dep = JSON.parse(fs.readFileSync(depFile, "utf8"));
    const leg = JSON.parse(fs.readFileSync(legacyFile, "utf8"));
    assert.equal(dep.chainId, 31337);
    assert.equal(leg.chainId, 31337);
    for (const name of ["EmbassyRegistry", "EmbassyJobs", "EmbassyAgreements"]) {
      assert.match(dep.contracts[name].address, /^0x[0-9a-fA-F]{40}$/);
      assert.ok(dep.contracts[name].block > 0);
      assert.match(dep.contracts[name].tx, /^0x[0-9a-fA-F]{64}$/);
      assert.equal(leg.contracts[name], dep.contracts[name].address);
    }

    // T1-CHN06-03: on-chain wiring & EIP-712 domains
    const regArt = JSON.parse(fs.readFileSync(path.join(CONTRACTS_DIR, "artifacts/contracts/EmbassyRegistry.sol/EmbassyRegistry.json"), "utf8"));
    const jobArt = JSON.parse(fs.readFileSync(path.join(CONTRACTS_DIR, "artifacts/contracts/EmbassyJobs.sol/EmbassyJobs.json"), "utf8"));
    const agrArt = JSON.parse(fs.readFileSync(path.join(CONTRACTS_DIR, "artifacts/contracts/EmbassyAgreements.sol/EmbassyAgreements.json"), "utf8"));
    const reg = new ethers.Contract(dep.contracts.EmbassyRegistry.address, regArt.abi, provider);
    const jobs = new ethers.Contract(dep.contracts.EmbassyJobs.address, jobArt.abi, provider);
    const agr = new ethers.Contract(dep.contracts.EmbassyAgreements.address, agrArt.abi, provider);

    assert.equal(await jobs.registry(), dep.contracts.EmbassyRegistry.address);
    assert.equal(await agr.registry(), dep.contracts.EmbassyRegistry.address);
    const rDom = await reg.eip712Domain();
    const aDom = await agr.eip712Domain();
    assert.equal(`${rDom.name}/${rDom.version}`, "EmbassyRegistry/2");
    assert.equal(`${aDom.name}/${aDom.version}`, "EmbassyAgreements/1");

    // T1-CHN06-04 & T3-PAIR-11: smoke-embassy.js against live deployed localhost
    const smokeOut = runHardhatScript(isoTmp, "scripts/smoke-embassy.js", ["--network", "localhost"]);
    assert.match(smokeOut, /SMOKE OK/);
  });

  it("T1-CHN06-05: self-contained in-process `npx hardhat run scripts/smoke-embassy.js` exits 0 with SMOKE OK", () => {
    const out = runHardhatScript(CONTRACTS_DIR, "scripts/smoke-embassy.js", []);
    assert.match(out, /deployed fresh contracts on the in-process network/);
    assert.match(out, /SMOKE OK/);
  });

  it("T1-CHN06-06: env template files document required Embassy variables without real secrets", () => {
    const contractsEnv = fs.readFileSync(path.join(CONTRACTS_DIR, ".env.example"), "utf8");
    const devEmbassyEnv = fs.readFileSync(path.join(REPO_ROOT, "dev/embassy/example.env"), "utf8");
    const deployEnv = fs.readFileSync(path.join(REPO_ROOT, "dev/deployment/env/example.env"), "utf8");

    for (const key of [
      "MONAD_RPC_URL",
      "DEPLOYER_PRIVATE_KEY",
      "EMBASSY_REGISTRY_ADDRESS",
      "EMBASSY_JOBS_ADDRESS",
      "EMBASSY_AGREEMENTS_ADDRESS",
      "EMBASSY_LISTENER_START_BLOCK",
    ]) {
      assert.ok(contractsEnv.includes(key), `contracts/.env.example missing ${key}`);
    }
    assert.ok(!/DEPLOYER_PRIVATE_KEY=0x[0-9a-fA-F]{64}/.test(contractsEnv), "contracts/.env.example must not hold a real key");
    assert.ok(deployEnv.includes("MONAD_RPC_URL="));
    assert.ok(deployEnv.includes("EMBASSY_REGISTRY_ADDRESS="));
    assert.ok(deployEnv.includes("EMBASSY_JOBS_ADDRESS="));
    assert.ok(devEmbassyEnv.includes("EMBASSY_HARDHAT_PORT="));
  });

  // ── F-CHN-06 Tier 2 ────────────────────────────────────────────────────────

  it("T2-CHN06-01: deploy-embassy.js refuses chainId mismatch in deployments file before spending gas", async () => {
    const tmp = createIsolatedDeployWorkspace(rpcURL, [acct9.privateKey]);
    try {
      fs.mkdirSync(path.join(tmp, "deployments"), { recursive: true });
      fs.writeFileSync(
        path.join(tmp, "deployments", "localhost.json"),
        JSON.stringify({ chainId: 10143, contracts: {} })
      );
      const balBefore = await provider.getBalance(acct9.address);
      assert.throws(
        () => runHardhatScript(tmp, "scripts/deploy-embassy.js", ["--network", "localhost"]),
        (err) => {
          const msg = String(err.stderr || err.stdout || err.message);
          assert.match(msg, /describes chainId 10143, not 31337; refusing to merge/);
          return true;
        }
      );
      const balAfter = await provider.getBalance(acct9.address);
      assert.equal(balAfter, balBefore);
    } finally {
      cleanupIsolatedWorkspace(tmp);
    }
  });

  it("T2-CHN06-02: deploy-embassy.js refuses unfunded deployer (0 balance) without writing deployments", () => {
    const unfunded = ethers.Wallet.createRandom();
    const tmp = createIsolatedDeployWorkspace(rpcURL, [unfunded.privateKey]);
    try {
      assert.throws(
        () =>
          runHardhatScript(tmp, "scripts/deploy-embassy.js", ["--network", "localhost"], {
            DEPLOYER_PRIVATE_KEY: unfunded.privateKey,
          }),
        (err) => {
          assert.match(String(err.stderr || err.stdout || err.message), /deployer has no balance/);
          return true;
        }
      );
      assert.equal(fs.existsSync(path.join(tmp, "deployments", "localhost.json")), false);
    } finally {
      cleanupIsolatedWorkspace(tmp);
    }
  });

  it("T2-CHN06-03: smoke-embassy.js fails when addresses are missing on non-hardhat network", () => {
    const tmp = createIsolatedDeployWorkspace(rpcURL, [acct9.privateKey, acct10.privateKey]);
    try {
      assert.throws(
        () => runHardhatScript(tmp, "scripts/smoke-embassy.js", ["--network", "localhost"]),
        (err) => {
          assert.match(
            String(err.stderr || err.stdout || err.message),
            /no Embassy addresses: set EMBASSY_\*_ADDRESS or deploy first/
          );
          return true;
        }
      );
    } finally {
      cleanupIsolatedWorkspace(tmp);
    }
  });

  it("T2-CHN06-04: smoke-embassy.js rejects SMOKE_SECOND_PRIVATE_KEY == primary signer", () => {
    assert.throws(
      () =>
        runHardhatScript(isoTmp, "scripts/smoke-embassy.js", ["--network", "localhost"], {
          SMOKE_SECOND_PRIVATE_KEY: acct9.privateKey,
        }),
      (err) => {
        assert.match(String(err.stderr || err.stdout || err.message), /node A and node B must be different wallets/);
        return true;
      }
    );
  });

  it("T2-CHN06-05: smoke-embassy.js rejects unfunded SMOKE_SECOND_PRIVATE_KEY", () => {
    const unfunded = ethers.Wallet.createRandom();
    assert.throws(
      () =>
        runHardhatScript(isoTmp, "scripts/smoke-embassy.js", ["--network", "localhost"], {
          SMOKE_SECOND_PRIVATE_KEY: unfunded.privateKey,
        }),
      (err) => {
        assert.match(String(err.stderr || err.stdout || err.message), /has no balance/);
        return true;
      }
    );
  });

  it("T2-CHN06-06: redeploy archives previous deployment into history[] and updates deployments.localhost.json", () => {
    const first = JSON.parse(fs.readFileSync(path.join(isoTmp, "deployments", "localhost.json"), "utf8"));
    const firstReg = first.contracts.EmbassyRegistry.address;

    runHardhatScript(isoTmp, "scripts/deploy-embassy.js", ["--network", "localhost"]);
    const second = JSON.parse(fs.readFileSync(path.join(isoTmp, "deployments", "localhost.json"), "utf8"));
    const leg = JSON.parse(fs.readFileSync(path.join(isoTmp, "deployments.localhost.json"), "utf8"));

    assert.notEqual(second.contracts.EmbassyRegistry.address, firstReg);
    assert.ok(Array.isArray(second.history) && second.history.length >= 1);
    assert.equal(second.history[second.history.length - 1].contracts.EmbassyRegistry.address, firstReg);
    assert.equal(leg.contracts.EmbassyRegistry, second.contracts.EmbassyRegistry.address);
  });

  // ── Tier 3 Pairwise (Hardhat contracts) ────────────────────────────────────

  it("T3-PAIR-01: F-CHN-01 x F-CHN-07 — third-party freezeNode blocks createJob/acceptJob while completeJob finishes", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const relayer = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "pair01-a");
    const { owner: ownerB } = await registerNode(registry, nodeB, "pair01-b");

    const s1 = scopeHash(["wms.read"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    const j1 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p1"), h("b1"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p1"), h("b1"), 64)).wait();
    const j2 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p2"), h("b2"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p2"), h("b2"), 64)).wait();
    await (await jobs.connect(nodeB).acceptJob(j2)).wait();

    const fSig = await signFreeze(registry, ownerB, nodeB.address, FAR);
    await (await registry.connect(relayer).freezeNode(nodeB.address, FAR, fSig)).wait();
    assert.equal(await registry.frozen(nodeB.address), true);

    await expectCustomError(jobs.connect(nodeA).createJob(nodeB.address, 1, h("p3"), h("b3"), 64), jobs, "NodeInactive");
    await expectCustomError(jobs.connect(nodeB).acceptJob(j1), jobs, "NodeInactive");
    await (await jobs.connect(nodeB).completeJob(j2, h("res"), h("rb"), 128, true)).wait();
    assert.equal((await jobs.jobs(j2)).state, 5n);
  });

  it("T3-PAIR-02: F-CHN-01 x F-CHN-09 — setOfficer revoke -> NotOfficer; freezeNode -> proposeAgreement NodeInactive", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "pair02-a");
    const { owner: ownerB } = await registerNode(registry, nodeB, "pair02-b");
    const offA = officerFor(nodeA.address, "p02a");
    const offB = officerFor(nodeB.address, "p02b");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const validUntil = (await latestTimestamp(provider)) + 86400n;
    const agId = h("pair02-ag");
    const tpl = h("pair02-tpl");
    const terms = h("pair02-terms");

    const propSig = await offA.signTypedData(
      dom,
      { ProposeAgreement: AGREEMENT_TYPES.ProposeAgreement },
      { agreementId: agId, requester: nodeA.address, provider: nodeB.address, templateHash: tpl, termsHash: terms, validUntil, maxRuns: 2, deadline: FAR }
    );
    await (await agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, validUntil, 2, FAR, propSig)).wait();
    const accSig = await offB.signTypedData(
      dom,
      { AgreementDecision: AGREEMENT_TYPES.AgreementDecision },
      { agreementId: agId, termsHash: terms, decision: 1, deadline: FAR }
    );
    await (await agreements.connect(nodeB).acceptAgreement(agId, FAR, accSig)).wait();

    // Revoke offB
    await addOfficer(registry, nodeB, ownerB, offB.address, false);
    const repId = h("pair02-rep");
    const ch = h("pair02-ch");
    const repSig = await offB.signTypedData(
      dom,
      { ReportApproval: AGREEMENT_TYPES.ReportApproval },
      { agreementId: agId, reportId: repId, contentHash: ch, deadline: FAR }
    );
    await expectCustomError(
      agreements.connect(nodeB).anchorReport(agId, repId, ch, FAR, repSig),
      agreements,
      "NotOfficer",
      (args) => assert.equal(args[0], offB.address)
    );

    // Freeze B -> proposeAgreement targeting B reverts NodeInactive(B)
    const fSig = await signFreeze(registry, ownerB, nodeB.address, FAR);
    await (await registry.connect(deployer).freezeNode(nodeB.address, FAR, fSig)).wait();

    const agId2 = h("pair02-ag2");
    const propSig2 = await offA.signTypedData(
      dom,
      { ProposeAgreement: AGREEMENT_TYPES.ProposeAgreement },
      { agreementId: agId2, requester: nodeA.address, provider: nodeB.address, templateHash: tpl, termsHash: terms, validUntil, maxRuns: 1, deadline: FAR }
    );
    await expectCustomError(
      agreements.connect(nodeA).proposeAgreement(agId2, nodeB.address, tpl, terms, validUntil, 1, FAR, propSig2),
      agreements,
      "NodeInactive",
      (args) => assert.equal(args[0], nodeB.address)
    );
  });
});
