// End-to-end smoke test of the Embassy contracts with two node wallets:
//   register ×2 (owner-signed, Registry v2) → deregister + register B again
//   (the re-registration path after a Registry redeploy or key loss; SMOKE_REREGISTER=0 skips it)
//   → setOfficer ×2
//   → proposeLink → acceptLink → createJob → acceptJob → completeJob
//   → proposeAgreement → acceptAgreement → anchorReport → confirmReceipt (EmbassyAgreements)
// then waits until the last block is `finalized` and reads JobCompleted and
// ReceiptConfirmed back with eth_getLogs(toBlock = "finalized") — the way the listener does.
//
// Owner and officer wallets only SIGN (ADR-K01): they are derived from the node address,
// hold no funds and need none.
//
// Signers:
//   node A = first configured account (DEPLOYER_PRIVATE_KEY on monad_testnet)
//   node B = SMOKE_SECOND_PRIVATE_KEY if set, else the second local account
// Addresses: EMBASSY_REGISTRY_ADDRESS / EMBASSY_JOBS_ADDRESS, else the deployments file
// for this chain; on the in-process `hardhat` network fresh contracts are deployed.
//
// Usage:
//   npx hardhat run scripts/smoke-embassy.js                       # in-process, self-contained
//   npm run node  &&  npm run deploy:embassy:local  &&  npm run smoke:embassy:local
//   SMOKE_SECOND_PRIVATE_KEY=… npm run smoke:embassy               # monad_testnet
const hre = require("hardhat");
const fs = require("fs");
const path = require("path");

const { ethers, network } = hre;
const h = (s) => ethers.keccak256(ethers.toUtf8Bytes(s));
const { FAR, ownerFor, signRegister, signSetOfficer, agreementsDomain, AGREEMENT_TYPES } = require("../test/helpers/embassy");
const officerFor = (node) => new ethers.Wallet(ethers.keccak256(ethers.toUtf8Bytes(`officer:${node.address.toLowerCase()}`)));

function addressesFromFile(chainId) {
  for (const name of ["deployments.json", `deployments.${network.name}.json`]) {
    const file = path.join(__dirname, "..", name);
    if (!fs.existsSync(file)) continue;
    const d = JSON.parse(fs.readFileSync(file, "utf8"));
    if (Number(d.chainId) === chainId && d.contracts?.EmbassyRegistry && d.contracts?.EmbassyJobs && d.contracts?.EmbassyAgreements) {
      return { registry: d.contracts.EmbassyRegistry, jobs: d.contracts.EmbassyJobs, agreements: d.contracts.EmbassyAgreements };
    }
  }
  return null;
}

async function resolveContracts(chainId, owner) {
  let addrs = null;
  const env = process.env;
  if (env.EMBASSY_REGISTRY_ADDRESS && env.EMBASSY_JOBS_ADDRESS && env.EMBASSY_AGREEMENTS_ADDRESS) {
    addrs = { registry: env.EMBASSY_REGISTRY_ADDRESS, jobs: env.EMBASSY_JOBS_ADDRESS, agreements: env.EMBASSY_AGREEMENTS_ADDRESS };
  } else {
    addrs = addressesFromFile(chainId);
  }
  if (!addrs) {
    if (network.name !== "hardhat") throw new Error("no Embassy addresses: set EMBASSY_*_ADDRESS or deploy first");
    const registry = await (await ethers.getContractFactory("EmbassyRegistry")).deploy(owner.address);
    const jobs = await (await ethers.getContractFactory("EmbassyJobs")).deploy(await registry.getAddress(), owner.address);
    const agreements = await (await ethers.getContractFactory("EmbassyAgreements")).deploy(await registry.getAddress(), owner.address);
    addrs = { registry: await registry.getAddress(), jobs: await jobs.getAddress(), agreements: await agreements.getAddress() };
    console.log("deployed fresh contracts on the in-process network");
  }
  return {
    registry: await ethers.getContractAt("EmbassyRegistry", addrs.registry),
    jobs: await ethers.getContractAt("EmbassyJobs", addrs.jobs),
    agreements: await ethers.getContractAt("EmbassyAgreements", addrs.agreements),
  };
}

async function resolveSigners() {
  const signers = await ethers.getSigners();
  const A = signers[0];
  let B;
  if (process.env.SMOKE_SECOND_PRIVATE_KEY) {
    B = new ethers.Wallet(process.env.SMOKE_SECOND_PRIVATE_KEY, ethers.provider);
  } else if (signers.length > 1) {
    B = signers[1];
  } else {
    throw new Error("second node wallet required: set SMOKE_SECOND_PRIVATE_KEY (funded)");
  }
  if (A.address === B.address) throw new Error("node A and node B must be different wallets");
  for (const s of [A, B]) {
    if ((await ethers.provider.getBalance(s.address)) === 0n) throw new Error(`${s.address} has no balance`);
  }
  return { A, B };
}

async function send(label, txPromise) {
  const tx = await txPromise;
  const r = await tx.wait();
  if (r.status !== 1) throw new Error(`${label} failed (${tx.hash})`);
  console.log(`  ✓ ${label.padEnd(12)} block ${r.blockNumber}  gas ${r.gasUsed}  ${tx.hash}`);
  return r;
}

async function ensureRegistered(registry, signer, tag) {
  if (await registry.isActive(signer.address)) {
    console.log(`  · ${tag} already registered (keyVersion ${await registry.keyVersionOf(signer.address)})`);
    return;
  }
  const key = h(`smoke-key-${tag}-${signer.address}`);
  const owner = ownerFor(signer);
  const sig = await signRegister(registry, owner, signer, key);
  await send(`register ${tag}`, registry.connect(signer).register(
    key, `https://smoke-${tag.toLowerCase()}.invalid/blobs`, `Smoke ${tag}`, owner.address, FAR, sig));
}

// F-CHN-06: deregister and register again with the SAME owner and a new key;
// keyVersion grows, the owner binding stays.
async function reregister(registry, signer, tag) {
  const before = await registry.keyVersionOf(signer.address);
  const owner = ownerFor(signer);
  await send(`deregister ${tag}`, registry.connect(signer).deregister());
  const key = h(`smoke-key-${tag}-${signer.address}-${Date.now()}`);
  const sig = await signRegister(registry, owner, signer, key);
  await send(`register ${tag}`, registry.connect(signer).register(
    key, `https://smoke-${tag.toLowerCase()}.invalid/blobs`, `Smoke ${tag}`, owner.address, FAR, sig));
  const after = await registry.keyVersionOf(signer.address);
  if (after !== before + 1n) throw new Error(`keyVersion ${before} → ${after}, expected +1`);
  if ((await registry.ownerOf(signer.address)) !== owner.address) throw new Error("owner binding changed on re-register");
  console.log(`    keyVersion ${before} → ${after}, owner kept`);
}

async function ensureOfficer(registry, node, tag) {
  const officer = officerFor(node);
  if (await registry.isOfficer(node.address, officer.address)) return officer;
  const sig = await signSetOfficer(registry, ownerFor(node), node, officer.address, true);
  await send(`officer ${tag}`, registry.connect(node).setOfficer(officer.address, true, FAR, sig));
  return officer;
}

async function waitFinalized(blockNumber) {
  const deadline = Date.now() + 120_000;
  for (;;) {
    const fin = await ethers.provider.send("eth_getBlockByNumber", ["finalized", false]);
    if (fin && BigInt(fin.number) >= BigInt(blockNumber)) return BigInt(fin.number);
    if (network.name === "hardhat" || network.name === "localhost") {
      await ethers.provider.send("evm_mine", []);                 // local chains finalize on mining
    } else {
      await new Promise((r) => setTimeout(r, 1000));
    }
    if (Date.now() > deadline) throw new Error(`block ${blockNumber} not finalized within 120s`);
  }
}

async function main() {
  const chainId = Number((await ethers.provider.getNetwork()).chainId);
  console.log(`\n=== Embassy smoke → ${network.name} (chainId ${chainId}) ===\n`);
  const { A, B } = await resolveSigners();
  const { registry, jobs, agreements } = await resolveContracts(chainId, A);
  console.log("registry:", await registry.getAddress());
  console.log("jobs    :", await jobs.getAddress());
  console.log("agreem. :", await agreements.getAddress());
  console.log("node A  :", A.address);
  console.log("node B  :", B.address, "\n");

  await ensureRegistered(registry, A, "A");
  await ensureRegistered(registry, B, "B");
  if (process.env.SMOKE_REREGISTER !== "0") await reregister(registry, B, "B");

  // A run-unique scope keeps reruns valid: an Active link is simply renegotiated.
  const scope = h(`smoke-scope-${Date.now()}`);
  await send("proposeLink", jobs.connect(A).proposeLink(B.address, scope));
  await send("acceptLink", jobs.connect(B).acceptLink(A.address, scope));

  const kv = await registry.keyVersionOf(B.address);
  const blobId = ethers.hexlify(ethers.randomBytes(32));
  const jobId = await jobs.connect(A).createJob.staticCall(B.address, kv, h(`payload-${blobId}`), blobId, 1024);
  const created = await send("createJob", jobs.connect(A).createJob(B.address, kv, h(`payload-${blobId}`), blobId, 1024));
  const ev = created.logs.map((l) => { try { return jobs.interface.parseLog(l); } catch { return null; } })
    .find((p) => p && p.name === "JobCreated");
  if (!ev || ev.args.jobId !== jobId) throw new Error("JobCreated jobId does not match the simulated id");
  console.log(`    jobId ${ethers.toBeHex(jobId, 32)}`);

  await send("acceptJob", jobs.connect(B).acceptJob(jobId));
  const done = await send("completeJob",
    jobs.connect(B).completeJob(jobId, h(`result-${blobId}`), ethers.hexlify(ethers.randomBytes(32)), 1024, true));

  // ── Agreement round trip (EmbassyAgreements v1) ──
  const offA = await ensureOfficer(registry, A, "A");
  const offB = await ensureOfficer(registry, B, "B");
  const dom = await agreementsDomain(agreements);
  const sign = (w, t, m) => w.signTypedData(dom, { [t]: AGREEMENT_TYPES[t] }, m);
  const agreementId = h(`smoke-agreement-${blobId}`);
  const terms = h(`smoke-terms-${blobId}`);
  const validUntil = BigInt((await ethers.provider.getBlock("latest")).timestamp) + 86400n;
  const proposal = { agreementId, requester: A.address, provider: B.address, templateHash: h("smoke-template"),
    termsHash: terms, validUntil, maxRuns: 1, deadline: FAR };
  await send("propose", agreements.connect(A).proposeAgreement(agreementId, B.address, proposal.templateHash, terms,
    validUntil, 1, FAR, await sign(offA, "ProposeAgreement", proposal)));
  await send("accept", agreements.connect(B).acceptAgreement(agreementId, FAR,
    await sign(offB, "AgreementDecision", { agreementId, termsHash: terms, decision: 1, deadline: FAR })));
  const reportId = h(`smoke-report-${blobId}`);
  const contentHash = h(`smoke-content-${blobId}`);
  await send("anchorReport", agreements.connect(B).anchorReport(agreementId, reportId, contentHash, FAR,
    await sign(offB, "ReportApproval", { agreementId, reportId, contentHash, deadline: FAR })));
  const confirmed = await send("confirmReceipt", agreements.connect(A).confirmReceipt(agreementId, reportId));
  await waitFinalized(confirmed.blockNumber);
  const reasonHash = h("smoke-schema-violations");
  const disputeSignature = await offA.signTypedData(dom, {
    ManualDispute: [
      { name: "agreementId", type: "bytes32" },
      { name: "reportId", type: "bytes32" },
      { name: "reasonHash", type: "bytes32" },
      { name: "deadline", type: "uint256" },
    ],
  }, { agreementId, reportId, reasonHash, deadline: FAR });
  const disputed = await send("manuallyDisputeReport", agreements.connect(A).manuallyDisputeReport(
    agreementId, reportId, reasonHash, FAR, disputeSignature));
  const snapshot = await agreements.agreements(agreementId);
  if (snapshot.status !== 5n || snapshot.confirmed !== 1n) {
    throw new Error("manual dispute changed the finalized receipt count or agreement status");
  }

  const fin = await waitFinalized(disputed.blockNumber);
  const logs = await jobs.queryFilter(jobs.filters.JobCompleted(jobId, A.address, B.address), done.blockNumber, "finalized");
  if (logs.length !== 1) throw new Error(`expected 1 finalized JobCompleted log, got ${logs.length}`);
  const receipts = await agreements.queryFilter(agreements.filters.ReceiptConfirmed(agreementId), confirmed.blockNumber, "finalized");
  if (receipts.length !== 1) throw new Error(`expected 1 finalized ReceiptConfirmed log, got ${receipts.length}`);
  const disputes = await agreements.queryFilter(agreements.filters.ReportManuallyDisputed(agreementId, reportId),
    disputed.blockNumber, "finalized");
  if (disputes.length !== 1 || disputes[0].args.reasonHash !== reasonHash) {
    throw new Error("expected one finalized ReportManuallyDisputed for the signed reason hash");
  }
  const state = (await jobs.jobs(jobId)).state;
  if (state !== 5n) throw new Error(`job state ${state}, expected Completed (5)`);
  console.log(`\n  ✓ JobCompleted read at finalized block ${fin} (event block ${done.blockNumber})`);
  console.log("\nSMOKE OK\n");
}

main().catch((e) => { console.error(e); process.exit(1); });
