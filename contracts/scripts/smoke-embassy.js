// End-to-end smoke test of the Embassy contracts with two node wallets:
//   register ×2 → proposeLink → acceptLink → createJob → acceptJob → completeJob
// then waits until the completing block is `finalized` and reads JobCompleted back with
// eth_getLogs(toBlock = "finalized") — the way the listener (#9) will (ADR §7).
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

function addressesFromFile(chainId) {
  for (const name of ["deployments.json", `deployments.${network.name}.json`]) {
    const file = path.join(__dirname, "..", name);
    if (!fs.existsSync(file)) continue;
    const d = JSON.parse(fs.readFileSync(file, "utf8"));
    if (Number(d.chainId) === chainId && d.contracts?.EmbassyRegistry && d.contracts?.EmbassyJobs) {
      return { registry: d.contracts.EmbassyRegistry, jobs: d.contracts.EmbassyJobs };
    }
  }
  return null;
}

async function resolveContracts(chainId, owner) {
  let addrs = null;
  if (process.env.EMBASSY_REGISTRY_ADDRESS && process.env.EMBASSY_JOBS_ADDRESS) {
    addrs = { registry: process.env.EMBASSY_REGISTRY_ADDRESS, jobs: process.env.EMBASSY_JOBS_ADDRESS };
  } else {
    addrs = addressesFromFile(chainId);
  }
  if (!addrs) {
    if (network.name !== "hardhat") throw new Error("no Embassy addresses: set EMBASSY_*_ADDRESS or deploy first");
    const registry = await (await ethers.getContractFactory("EmbassyRegistry")).deploy(owner.address);
    const jobs = await (await ethers.getContractFactory("EmbassyJobs")).deploy(await registry.getAddress(), owner.address);
    addrs = { registry: await registry.getAddress(), jobs: await jobs.getAddress() };
    console.log("deployed fresh contracts on the in-process network");
  }
  return {
    registry: await ethers.getContractAt("EmbassyRegistry", addrs.registry),
    jobs: await ethers.getContractAt("EmbassyJobs", addrs.jobs),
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
  await send(`register ${tag}`, registry.connect(signer).register(
    h(`smoke-key-${tag}-${signer.address}`), `https://smoke-${tag.toLowerCase()}.invalid/blobs`, `Smoke ${tag}`));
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
  const { registry, jobs } = await resolveContracts(chainId, A);
  console.log("registry:", await registry.getAddress());
  console.log("jobs    :", await jobs.getAddress());
  console.log("node A  :", A.address);
  console.log("node B  :", B.address, "\n");

  await ensureRegistered(registry, A, "A");
  await ensureRegistered(registry, B, "B");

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

  const fin = await waitFinalized(done.blockNumber);
  const logs = await jobs.queryFilter(jobs.filters.JobCompleted(jobId, A.address, B.address), done.blockNumber, "finalized");
  if (logs.length !== 1) throw new Error(`expected 1 finalized JobCompleted log, got ${logs.length}`);
  const state = (await jobs.jobs(jobId)).state;
  if (state !== 5n) throw new Error(`job state ${state}, expected Completed (5)`);
  console.log(`\n  ✓ JobCompleted read at finalized block ${fin} (event block ${done.blockNumber})`);
  console.log("\nSMOKE OK\n");
}

main().catch((e) => { console.error(e); process.exit(1); });
