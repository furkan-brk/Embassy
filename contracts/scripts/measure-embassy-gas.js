// Measures worst-case gasUsed per EmbassyRegistry / EmbassyJobs / EmbassyAgreements method on the in-process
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

const {
  h, FAR, ownerFor, signRegister, signSetOfficer, signFreeze, agreementsDomain, AGREEMENT_TYPES,
} = require("../test/helpers/embassy");

const OUT = path.join(__dirname, "..", "test", "vectors", "embassy-gas.json");
const MAX_ENDPOINT = "https://" + "e".repeat(256 - 8);
const MAX_NAME = "n".repeat(64);

async function main() {
  if (network.name !== "hardhat") throw new Error("run on the in-process hardhat network only");
  const [owner, A, B, C, OA, OB, D] = await ethers.getSigners();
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
  const agreements = await (await ethers.getContractFactory("EmbassyAgreements"))
    .deploy(await registry.getAddress(), owner.address);
  gas["deploy:EmbassyAgreements"] = Number((await agreements.deploymentTransaction().wait()).gasUsed);

  // v2 register: owner-signed (first registration also writes ownerOf + ownerNonce).
  const reg = async (signer, key, ep, name) => {
    const o = ownerFor(signer);
    const sig = await signRegister(registry, o, signer, key);
    await measure("EmbassyRegistry.register", registry.connect(signer), "register", key, ep, name, o.address, FAR, sig);
  };

  // ── Registry ──
  await reg(A, h("kA"), MAX_ENDPOINT, MAX_NAME);
  await reg(B, h("kB"), MAX_ENDPOINT, MAX_NAME);
  await reg(C, h("kC"), "https://c", "C");
  await measure("EmbassyRegistry.rotateKey", registry.connect(C), "rotateKey", h("kC2"), true);
  await measure("EmbassyRegistry.updateEndpoint", registry.connect(C), "updateEndpoint", MAX_ENDPOINT);   // 1 → 8 slots
  await measure("EmbassyRegistry.updateDisplayName", registry.connect(C), "updateDisplayName", MAX_NAME); // short → 2 slots
  await measure("EmbassyRegistry.deregister", registry.connect(C), "deregister");
  await reg(C, h("kC3"), MAX_ENDPOINT, MAX_NAME); // re-register
  const officer = async (node, off, active) => {
    const sig = await signSetOfficer(registry, ownerFor(node), node, off.address, active);
    await measure("EmbassyRegistry.setOfficer", registry.connect(node), "setOfficer", off.address, active, FAR, sig);
  };
  await officer(A, OA, true); // 0 → 1
  await officer(B, OB, true);
  await officer(C, OA, true);
  await officer(C, OA, false); // 1 → 0 (refund; estimateGas covers it)
  await reg(D, h("kD"), "https://d", "D");
  await measure("EmbassyRegistry.freezeNode", registry.connect(owner), "freezeNode", D.address, FAR,
    await signFreeze(registry, ownerFor(D), D.address));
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

  // ── Agreements (A requester with officer OA, B provider with officer OB) ──
  const dom = await agreementsDomain(agreements);
  const sign = (w, t, m) => w.signTypedData(dom, { [t]: AGREEMENT_TYPES[t] }, m);
  const now = BigInt((await ethers.provider.getBlock("latest")).timestamp);
  const until = now + 365n * 86400n;
  const propose = async (id, maxRuns) => {
    const m = { agreementId: id, requester: A.address, provider: B.address, templateHash: h("tpl"),
      termsHash: h(`terms-${id}`), validUntil: until, maxRuns, deadline: FAR };
    await measure("EmbassyAgreements.proposeAgreement", agreements.connect(A), "proposeAgreement",
      id, B.address, m.templateHash, m.termsHash, until, maxRuns, FAR, await sign(OA, "ProposeAgreement", m));
  };
  const decide = async (fn, caller, off, id, decision, ...extra) => {
    const sig = await sign(off, "AgreementDecision", { agreementId: id, termsHash: h(`terms-${id}`), decision, deadline: FAR });
    await measure(`EmbassyAgreements.${fn}`, agreements.connect(caller), fn, id, ...extra, FAR, sig);
  };
  const anchor = async (id, rid, ch) => {
    const sig = await sign(OB, "ReportApproval", { agreementId: id, reportId: rid, contentHash: ch, deadline: FAR });
    await measure("EmbassyAgreements.anchorReport", agreements.connect(B), "anchorReport", id, rid, ch, FAR, sig);
  };
  const G1 = h("g1"), G2 = h("g2"), G3 = h("g3"), G4 = h("g4");
  await propose(G1, 2);
  await decide("acceptAgreement", B, OB, G1, 1);
  await anchor(G1, h("r1"), h("c1"));
  await anchor(G1, h("r2"), h("c2"));
  await anchor(G1, h("r3"), h("c3"));
  await measure("EmbassyAgreements.confirmReceipt", agreements.connect(A), "confirmReceipt", G1, h("r1"));
  await measure("EmbassyAgreements.disputeReport", agreements.connect(A), "disputeReport", G1, h("r3"), h("x"));
  await measure("EmbassyAgreements.confirmReceipt", agreements.connect(A), "confirmReceipt", G1, h("r2")); // → Fulfilled
  await propose(G2, 1);
  await decide("rejectAgreement", B, OB, G2, 2, h("reason"));
  await propose(G3, 1);
  await decide("cancelAgreement", A, OA, G3, 3);
  await propose(G4, 1);
  await decide("acceptAgreement", B, OB, G4, 1);
  await decide("requestCancellation", A, OA, G4, 4);
  await decide("requestCancellation", B, OB, G4, 4); // completes the cancellation
  await measure("EmbassyAgreements.anchorAuditHead", agreements.connect(A), "anchorAuditHead", 1, h("head-1"));
  await measure("EmbassyAgreements.anchorAuditHead", agreements.connect(A), "anchorAuditHead", 2, h("head-2"));

  const sorted = Object.fromEntries(Object.entries(gas).sort(([a], [b]) => a.localeCompare(b)));
  fs.mkdirSync(path.dirname(OUT), { recursive: true });
  fs.writeFileSync(OUT, JSON.stringify(sorted, null, 2) + "\n");
  console.table(sorted);
  console.log(`written: ${path.relative(process.cwd(), OUT)}`);
}

main().catch((e) => { console.error(e); process.exit(1); });
