// Measures worst-case gasUsed per EmbassyRegistry / EmbassyJobs method on the in-process
// Hardhat network and writes test/vectors/embassy-gas.json ({ method: gasUsed }).
//
// The Go clients derive their fixed per-method gas limits from these numbers (× 1.25,
// plan §1b). Monad charges by gas LIMIT, so the limits must be tight but must also
// cover the worst case — hence every call below is the most expensive variant:
// first-time (zero → non-zero) storage writes and maximum-length strings.
//
// Usage: npx hardhat run scripts/measure-embassy-gas.js
const { ethers, network } = require("hardhat");
const fs = require("fs");
const path = require("path");

const OUT = path.join(__dirname, "..", "test", "vectors", "embassy-gas.json");
const h = (s) => ethers.keccak256(ethers.toUtf8Bytes(s));
const MAX_ENDPOINT = "https://" + "e".repeat(256 - 8);
const MAX_NAME = "n".repeat(64);

async function main() {
  if (network.name !== "hardhat") throw new Error("run on the in-process hardhat network only");
  const [owner, A, B, C] = await ethers.getSigners();
  const gas = {};
  // Records max(eth_estimateGas, receipt.gasUsed). gasUsed is net of storage-clearing
  // refunds, but the gas LIMIT must cover execution before the refund — estimateGas
  // returns that minimum limit, so it is the number the Go limits must be based on.
  const measure = async (label, contract, fn, ...args) => {
    const est = await contract[fn].estimateGas(...args);
    const r = await (await contract[fn](...args)).wait();
    gas[label] = Math.max(gas[label] || 0, Number(est), Number(r.gasUsed));
  };

  const registry = await (await ethers.getContractFactory("EmbassyRegistry")).deploy(owner.address);
  const jobs = await (await ethers.getContractFactory("EmbassyJobs")).deploy(await registry.getAddress(), owner.address);
  gas["deploy:EmbassyRegistry"] = Number((await registry.deploymentTransaction().wait()).gasUsed);
  gas["deploy:EmbassyJobs"] = Number((await jobs.deploymentTransaction().wait()).gasUsed);

  // ── Registry ──
  await measure("EmbassyRegistry.register", registry.connect(A), "register", h("kA"), MAX_ENDPOINT, MAX_NAME);
  await measure("EmbassyRegistry.register", registry.connect(B), "register", h("kB"), MAX_ENDPOINT, MAX_NAME);
  await measure("EmbassyRegistry.register", registry.connect(C), "register", h("kC"), "https://c", "C");
  await measure("EmbassyRegistry.rotateKey", registry.connect(C), "rotateKey", h("kC2"), true);
  await measure("EmbassyRegistry.updateEndpoint", registry.connect(C), "updateEndpoint", MAX_ENDPOINT);   // 1 → 8 slots
  await measure("EmbassyRegistry.updateDisplayName", registry.connect(C), "updateDisplayName", MAX_NAME); // short → 2 slots
  await measure("EmbassyRegistry.deregister", registry.connect(C), "deregister");
  await measure("EmbassyRegistry.register", registry.connect(C), "register", h("kC3"), MAX_ENDPOINT, MAX_NAME); // re-register
  await measure("EmbassyRegistry.pause", registry, "pause");
  await measure("EmbassyRegistry.unpause", registry, "unpause");

  // ── Links (fresh slots) ──
  const S1 = h("scope-1"), S2 = h("scope-2");
  await measure("EmbassyJobs.proposeLink", jobs.connect(A), "proposeLink", B.address, S1);
  await measure("EmbassyJobs.counterLink", jobs.connect(B), "counterLink", A.address, S2);
  await measure("EmbassyJobs.acceptCounter", jobs.connect(A), "acceptCounter", B.address, S2);
  await measure("EmbassyJobs.setGrant", jobs.connect(B), "setGrant", A.address, h("grant")); // 0 → non-zero
  await measure("EmbassyJobs.proposeLink", jobs.connect(A), "proposeLink", C.address, S1);
  await measure("EmbassyJobs.rejectLink", jobs.connect(C), "rejectLink", A.address, C.address);
  await measure("EmbassyJobs.proposeLink", jobs.connect(A), "proposeLink", C.address, S1);
  await measure("EmbassyJobs.acceptLink", jobs.connect(C), "acceptLink", A.address, S1);
  await measure("EmbassyJobs.setGrant", jobs.connect(C), "setGrant", A.address, h("grant"));
  await measure("EmbassyJobs.proposeLink", jobs.connect(A), "proposeLink", C.address, S2); // pending alongside Active
  await measure("EmbassyJobs.revokeLink", jobs.connect(A), "revokeLink", A.address, C.address); // Active + grant + pending

  await measure("EmbassyJobs.proposeLink", jobs.connect(B), "proposeLink", C.address, S1);
  await measure("EmbassyJobs.counterLink", jobs.connect(C), "counterLink", B.address, S2);
  await measure("EmbassyJobs.rejectLink", jobs.connect(B), "rejectLink", B.address, C.address);
  await measure("EmbassyJobs.proposeLink", jobs.connect(B), "proposeLink", C.address, S1);
  await measure("EmbassyJobs.acceptLink", jobs.connect(C), "acceptLink", B.address, S1);
  await measure("EmbassyJobs.revokeLink", jobs.connect(C), "revokeLink", B.address, C.address); // nothing to refund

  // ── Jobs ──
  const kvB = await registry.keyVersionOf(B.address);
  const nextId = () => jobs.connect(A).createJob.staticCall(B.address, kvB, h("payload"), h("blob"), 1024);
  let id = await nextId();
  await measure("EmbassyJobs.createJob", jobs.connect(A), "createJob", B.address, kvB, h("payload"), h("blob"), 8 * 1024 * 1024); // first job: nonce 0 → 1
  await measure("EmbassyJobs.acceptJob", jobs.connect(B), "acceptJob", id);
  await measure("EmbassyJobs.completeJob", jobs.connect(B), "completeJob", id, h("result"), h("rblob"), 4096, true);
  id = await nextId();
  await measure("EmbassyJobs.createJob", jobs.connect(A), "createJob", B.address, kvB, h("payload"), h("blob"), 8 * 1024 * 1024);
  await measure("EmbassyJobs.rejectJob", jobs.connect(B), "rejectJob", id, 7);
  id = await nextId();
  await measure("EmbassyJobs.createJob", jobs.connect(A), "createJob", B.address, kvB, h("payload"), h("blob"), 8 * 1024 * 1024);
  await measure("EmbassyJobs.cancelJob", jobs.connect(A), "cancelJob", id);
  await measure("EmbassyJobs.pause", jobs, "pause");
  await measure("EmbassyJobs.unpause", jobs, "unpause");

  const sorted = Object.fromEntries(Object.entries(gas).sort(([a], [b]) => a.localeCompare(b)));
  fs.mkdirSync(path.dirname(OUT), { recursive: true });
  fs.writeFileSync(OUT, JSON.stringify(sorted, null, 2) + "\n");
  console.table(sorted);
  console.log(`written: ${path.relative(process.cwd(), OUT)}`);
}

main().catch((e) => { console.error(e); process.exit(1); });
