"use strict";

const { describe, it, before } = require("node:test");
const assert = require("node:assert/strict");
const path = require("node:path");
const {
  CONTRACTS_DIR,
  ethers,
  FAR,
  ZERO,
  h,
  hardhatWallet,
  getProvider,
  ensureRpcReady,
  deployFreshEmbassyStack,
  ownerFor,
  officerFor,
  AGREEMENT_TYPES,
  agreementsDomain,
  signRegister,
  signSetOfficer,
  signFreeze,
  registerNode,
  addOfficer,
  scopeHash,
  fundFreshWallet,
  latestTimestamp,
  execFileSync,
} = require("./lib/harness");

describe("Tier 1 — Smart Contract E2E (F-CHN-01, F-CHN-07, F-CHN-09, F-CHN-08)", () => {
  let provider;
  let deployer;

  before(async () => {
    provider = getProvider();
    await ensureRpcReady(provider);
    deployer = hardhatWallet(1, provider);
  });

  // ── F-CHN-01 ───────────────────────────────────────────────────────────────

  it("T1-CHN01-01: EmbassyRegistry v2 owner-bound register() with zero-gas owner EIP-712 sig", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const operator = await fundFreshWallet(deployer, provider);
    const owner = ownerFor(operator.address);
    assert.equal(await provider.getBalance(owner.address), 0n);

    const encPubKey = h("enc-key-01");
    const deadline = FAR;
    const ownerSig = await signRegister(registry, owner, operator.address, encPubKey, deadline, 0n);
    const tx = await registry
      .connect(operator)
      .register(encPubKey, "https://node-a.local/blobs", "NovaRetail", owner.address, deadline, ownerSig);
    const receipt = await tx.wait();
    assert.equal(receipt.status, 1);

    const evReg = receipt.logs
      .map((l) => { try { return registry.interface.parseLog(l); } catch { return null; } })
      .filter(Boolean);
    assert.ok(evReg.some((e) => e.name === "NodeRegistered"));
    assert.ok(evReg.some((e) => e.name === "NodeOwnerBound" && e.args.owner === owner.address));

    assert.equal(await registry.isActive(operator.address), true);
    assert.equal(await registry.ownerOf(operator.address), owner.address);
    assert.equal(await registry.ownerNonce(operator.address), 1n);
    assert.equal(await registry.keyVersionOf(operator.address), 1n);
    assert.equal(await registry.frozen(operator.address), false);
  });

  it("T1-CHN01-02: EmbassyRegistry v2 setOfficer(true) then setOfficer(false) lifecycle", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const operator = await fundFreshWallet(deployer, provider);
    const { owner } = await registerNode(registry, operator, "chn01-02");
    const officer = officerFor(operator.address, "off1").address;

    assert.equal(await registry.isOfficer(operator.address, officer), false);
    assert.equal(await registry.ownerNonce(operator.address), 1n);

    const sigAdd = await signSetOfficer(registry, owner, operator.address, officer, true, FAR, 1n);
    const r1 = await (await registry.connect(operator).setOfficer(officer, true, FAR, sigAdd)).wait();
    const ev1 = r1.logs.map((l) => registry.interface.parseLog(l)).find((e) => e.name === "OfficerSet");
    assert.equal(ev1.args.node, operator.address);
    assert.equal(ev1.args.officer, officer);
    assert.equal(ev1.args.active, true);
    assert.equal(ev1.args.nonce, 1n);
    assert.equal(await registry.isOfficer(operator.address, officer), true);

    const sigRem = await signSetOfficer(registry, owner, operator.address, officer, false, FAR, 2n);
    const r2 = await (await registry.connect(operator).setOfficer(officer, false, FAR, sigRem)).wait();
    const ev2 = r2.logs.map((l) => registry.interface.parseLog(l)).find((e) => e.name === "OfficerSet");
    assert.equal(ev2.args.active, false);
    assert.equal(ev2.args.nonce, 2n);
    assert.equal(await registry.isOfficer(operator.address, officer), false);
    assert.equal(await registry.ownerNonce(operator.address), 3n);
  });

  it("T1-CHN01-03: updateEndpoint, updateDisplayName, and rotateKey(compromised=true)", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const operator = await fundFreshWallet(deployer, provider);
    await registerNode(registry, operator, "chn01-03");

    const rEp = await (await registry.connect(operator).updateEndpoint("https://node-a.new/blobs")).wait();
    const evEp = rEp.logs.map((l) => registry.interface.parseLog(l)).find((e) => e.name === "NodeUpdated");
    assert.equal(evEp.args.blobEndpoint, "https://node-a.new/blobs");

    const rName = await (await registry.connect(operator).updateDisplayName("NovaRetail v2")).wait();
    const evName = rName.logs.map((l) => registry.interface.parseLog(l)).find((e) => e.name === "NodeUpdated");
    assert.equal(evName.args.displayName, "NovaRetail v2");

    const newKey = h("rotated-key-03");
    const rRot = await (await registry.connect(operator).rotateKey(newKey, true)).wait();
    const evRot = rRot.logs.map((l) => registry.interface.parseLog(l)).find((e) => e.name === "NodeKeyRotated");
    assert.equal(evRot.args.encPubKey, newKey);
    assert.equal(evRot.args.keyVersion, 2n);
    assert.equal(evRot.args.compromised, true);

    const node = await registry.nodes(operator.address);
    assert.equal(node.keyVersion, 2n);
    assert.equal(node.keyCompromised, true);
    assert.equal(node.blobEndpoint, "https://node-a.new/blobs");
    assert.equal(node.displayName, "NovaRetail v2");
  });

  it("T1-CHN01-04: deregister preserves owner & keyVersion; re-register increments keyVersion", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const operator = await fundFreshWallet(deployer, provider);
    const { owner } = await registerNode(registry, operator, "chn01-04");
    await (await registry.connect(operator).rotateKey(h("rot-04"), false)).wait();
    assert.equal(await registry.keyVersionOf(operator.address), 2n);

    const rDer = await (await registry.connect(operator).deregister()).wait();
    assert.ok(rDer.logs.map((l) => registry.interface.parseLog(l)).some((e) => e.name === "NodeDeregistered"));
    assert.equal(await registry.isActive(operator.address), false);
    assert.equal(await registry.ownerOf(operator.address), owner.address);
    assert.equal(await registry.keyVersionOf(operator.address), 2n);

    const newKey = h("rereg-key-04");
    const sig = await signRegister(registry, owner, operator.address, newKey, FAR, 1n);
    await (await registry.connect(operator).register(newKey, "https://rereg.invalid/blobs", "Rereg", owner.address, FAR, sig)).wait();
    const node = await registry.nodes(operator.address);
    assert.equal(node.active, true);
    assert.equal(node.keyVersion, 3n);
    assert.equal(node.keyCompromised, false);
    assert.equal(await registry.ownerNonce(operator.address), 2n);
  });

  it("T1-CHN01-05: freezeNode succeeds while paused and relayed by unrelated third-party wallet", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const operator = await fundFreshWallet(deployer, provider);
    const thirdParty = await fundFreshWallet(deployer, provider);
    const { owner } = await registerNode(registry, operator, "chn01-05");

    await (await registry.connect(deployer).pause()).wait();
    assert.equal(await registry.paused(), true);

    const freezeSig = await signFreeze(registry, owner, operator.address, FAR);
    const r = await (await registry.connect(thirdParty).freezeNode(operator.address, FAR, freezeSig)).wait();
    const ev = r.logs.map((l) => registry.interface.parseLog(l)).find((e) => e.name === "NodeFrozen");
    assert.equal(ev.args.node, operator.address);
    assert.equal(ev.args.owner, owner.address);
    assert.equal(await registry.frozen(operator.address), true);
    assert.equal(await registry.isActive(operator.address), false);
    assert.equal(await registry.ownerNonce(operator.address), 2n);
  });

  it("T1-CHN01-06: eip712Domain() and domainSeparator() match EIP-712 0x1901 off-chain encoding", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const dom = await registry.eip712Domain();
    const regAddr = await registry.getAddress();
    assert.equal(dom.name, "EmbassyRegistry");
    assert.equal(dom.version, "2");
    assert.equal(dom.chainId, 31337n);
    assert.equal(dom.verifyingContract, regAddr);

    const expectedSep = ethers.TypedDataEncoder.hashDomain({
      name: "EmbassyRegistry",
      version: "2",
      chainId: 31337,
      verifyingContract: regAddr,
    });
    assert.equal(await registry.domainSeparator(), expectedSep);
  });

  // ── F-CHN-07 ───────────────────────────────────────────────────────────────

  it("T1-CHN07-01: EmbassyJobs bound to Registry v2; proposeLink + acceptLink activates v1", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    assert.equal(await jobs.registry(), await registry.getAddress());

    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jobs-a1");
    await registerNode(registry, nodeB, "jobs-b1");

    const s1 = scopeHash(["wms.stock.get"]);
    const rProp = await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    assert.ok(rProp.logs.map((l) => jobs.interface.parseLog(l)).some((e) => e.name === "LinkProposed"));

    const rAcc = await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();
    const evAcc = rAcc.logs.map((l) => jobs.interface.parseLog(l)).find((e) => e.name === "LinkActivated");
    assert.equal(evAcc.args.agreedScopeHash, s1);
    assert.equal(evAcc.args.version, 1n);

    const lnk = await jobs.links(nodeA.address, nodeB.address);
    assert.equal(lnk.state, 1n); // Active
    assert.equal(lnk.version, 1n);
  });

  it("T1-CHN07-02: counterLink -> acceptCounter -> setGrant increments version and sets grantScopeHash", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jobs-a2");
    await registerNode(registry, nodeB, "jobs-b2");

    const s1 = scopeHash(["wms.stock.get"]);
    const s2 = scopeHash(["wms.stock.get", "wms.shipments.list"]);
    const grant = scopeHash(["wms.audit.read"]);

    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    const rCnt = await (await jobs.connect(nodeB).counterLink(nodeA.address, s2)).wait();
    assert.ok(rCnt.logs.map((l) => jobs.interface.parseLog(l)).some((e) => e.name === "LinkCountered"));

    const rAcc = await (await jobs.connect(nodeA).acceptCounter(nodeB.address, s2)).wait();
    const evAcc = rAcc.logs.map((l) => jobs.interface.parseLog(l)).find((e) => e.name === "LinkActivated");
    assert.equal(evAcc.args.agreedScopeHash, s2);
    assert.equal(evAcc.args.version, 1n);

    const rGr = await (await jobs.connect(nodeB).setGrant(nodeA.address, grant)).wait();
    const evGr = rGr.logs.map((l) => jobs.interface.parseLog(l)).find((e) => e.name === "LinkGrantSet");
    assert.equal(evGr.args.grantScopeHash, grant);
    assert.equal(evGr.args.version, 2n);

    const lnk = await jobs.links(nodeA.address, nodeB.address);
    assert.equal(lnk.grantScopeHash, grant);
    assert.equal(lnk.version, 2n);
  });

  it("T1-CHN07-03: createJob -> acceptJob -> completeJob lifecycle and senderNonce", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jobs-a3");
    await registerNode(registry, nodeB, "jobs-b3");

    const s1 = scopeHash(["wms.stock.get"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    const payloadHash = h("payload-03");
    const blobId = h("blob-03");
    const jobId = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, payloadHash, blobId, 1024);
    const rCr = await (await jobs.connect(nodeA).createJob(nodeB.address, 1, payloadHash, blobId, 1024)).wait();
    assert.ok(rCr.logs.map((l) => jobs.interface.parseLog(l)).some((e) => e.name === "JobCreated" && e.args.jobId === jobId));
    assert.equal(await jobs.senderNonce(nodeA.address), 1n);

    const rAc = await (await jobs.connect(nodeB).acceptJob(jobId)).wait();
    assert.ok(rAc.logs.map((l) => jobs.interface.parseLog(l)).some((e) => e.name === "JobAccepted"));

    const resHash = h("result-03");
    const resBlob = h("res-blob-03");
    const rCo = await (await jobs.connect(nodeB).completeJob(jobId, resHash, resBlob, 512, true)).wait();
    const evCo = rCo.logs.map((l) => jobs.interface.parseLog(l)).find((e) => e.name === "JobCompleted");
    assert.equal(evCo.args.ok, true);

    const job = await jobs.jobs(jobId);
    assert.equal(job.state, 5n); // Completed
    assert.equal(job.resultHash, resHash);
  });

  it("T1-CHN07-04: rejectJob(reasonCode=2) and cancelJob(Open)", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jobs-a4");
    await registerNode(registry, nodeB, "jobs-b4");

    const s1 = scopeHash(["wms.stock.get"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    const j1 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p1"), h("b1"), 256);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p1"), h("b1"), 256)).wait();
    const j2 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p2"), h("b2"), 256);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p2"), h("b2"), 256)).wait();

    const rRej = await (await jobs.connect(nodeB).rejectJob(j1, 2)).wait();
    const evRej = rRej.logs.map((l) => jobs.interface.parseLog(l)).find((e) => e.name === "JobRejected");
    assert.equal(evRej.args.reasonCode, 2n);

    const rCan = await (await jobs.connect(nodeA).cancelJob(j2)).wait();
    assert.ok(rCan.logs.map((l) => jobs.interface.parseLog(l)).some((e) => e.name === "JobCancelled"));

    assert.equal((await jobs.jobs(j1)).state, 3n); // Rejected
    assert.equal((await jobs.jobs(j2)).state, 4n); // Cancelled
  });

  it("T1-CHN07-05: grantScopeHash persists across link scope renegotiation", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jobs-a5");
    await registerNode(registry, nodeB, "jobs-b5");

    const s1 = scopeHash(["t1"]);
    const grant = scopeHash(["g1"]);
    const s3 = scopeHash(["t1", "t2"]);

    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();
    await (await jobs.connect(nodeB).setGrant(nodeA.address, grant)).wait();

    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s3)).wait();
    const r = await (await jobs.connect(nodeB).acceptLink(nodeA.address, s3)).wait();
    const ev = r.logs.map((l) => jobs.interface.parseLog(l)).find((e) => e.name === "LinkActivated");
    assert.equal(ev.args.agreedScopeHash, s3);
    assert.equal(ev.args.version, 3n);

    const lnk = await jobs.links(nodeA.address, nodeB.address);
    assert.equal(lnk.grantScopeHash, grant);
  });

  it("T1-CHN07-06: EmbassyJobs Hardhat unit suites pass without modifying repo", () => {
    const npxBin = process.platform === "win32" ? "npx.cmd" : "npx";
    const out = execFileSync(
      npxBin,
      ["hardhat", "test", "--no-compile", "test/EmbassyJobs.links.test.js", "test/EmbassyJobs.jobs.test.js"],
      { cwd: CONTRACTS_DIR, encoding: "utf8", shell: process.platform === "win32" }
    );
    assert.match(out, /passing/i);
  });

  // ── F-CHN-09 ───────────────────────────────────────────────────────────────

  it("T1-CHN09-01: EmbassyAgreements proposeAgreement + acceptAgreement activates agreement", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "agr-a1");
    const { owner: ownerB } = await registerNode(registry, nodeB, "agr-b1");
    const offA = officerFor(nodeA.address, "a1");
    const offB = officerFor(nodeB.address, "b1");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const now = await latestTimestamp(provider);
    const agId = h("ag-09-01");
    const tpl = h("tpl-09-01");
    const terms = h("terms-09-01");
    const validUntil = now + 86400n;

    const propSig = await offA.signTypedData(
      dom,
      { ProposeAgreement: AGREEMENT_TYPES.ProposeAgreement },
      { agreementId: agId, requester: nodeA.address, provider: nodeB.address, templateHash: tpl, termsHash: terms, validUntil, maxRuns: 2, deadline: FAR }
    );
    const rProp = await (await agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, validUntil, 2, FAR, propSig)).wait();
    assert.ok(rProp.logs.map((l) => agreements.interface.parseLog(l)).some((e) => e.name === "AgreementProposed"));

    const accSig = await offB.signTypedData(
      dom,
      { AgreementDecision: AGREEMENT_TYPES.AgreementDecision },
      { agreementId: agId, termsHash: terms, decision: 1, deadline: FAR }
    );
    const rAcc = await (await agreements.connect(nodeB).acceptAgreement(agId, FAR, accSig)).wait();
    assert.ok(rAcc.logs.map((l) => agreements.interface.parseLog(l)).some((e) => e.name === "AgreementAccepted"));

    const ag = await agreements.agreements(agId);
    assert.equal(ag.status, 2n); // Active
    assert.equal(await agreements.isActive(agId), true);
  });

  it("T1-CHN09-02: rejectAgreement (decision=2) and cancelAgreement (decision=3)", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "agr-a2");
    const { owner: ownerB } = await registerNode(registry, nodeB, "agr-b2");
    const offA = officerFor(nodeA.address, "a2");
    const offB = officerFor(nodeB.address, "b2");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const now = await latestTimestamp(provider);
    const validUntil = now + 86400n;
    const tpl = h("tpl-09-02");
    const terms = h("terms-09-02");
    const id1 = h("ag-09-02-1");
    const id2 = h("ag-09-02-2");

    for (const id of [id1, id2]) {
      const sig = await offA.signTypedData(
        dom,
        { ProposeAgreement: AGREEMENT_TYPES.ProposeAgreement },
        { agreementId: id, requester: nodeA.address, provider: nodeB.address, templateHash: tpl, termsHash: terms, validUntil, maxRuns: 1, deadline: FAR }
      );
      await (await agreements.connect(nodeA).proposeAgreement(id, nodeB.address, tpl, terms, validUntil, 1, FAR, sig)).wait();
    }

    const reasonHash = h("too-expensive");
    const rejSig = await offB.signTypedData(
      dom,
      { AgreementDecision: AGREEMENT_TYPES.AgreementDecision },
      { agreementId: id1, termsHash: terms, decision: 2, deadline: FAR }
    );
    const rRej = await (await agreements.connect(nodeB).rejectAgreement(id1, reasonHash, FAR, rejSig)).wait();
    const evRej = rRej.logs.map((l) => agreements.interface.parseLog(l)).find((e) => e.name === "AgreementRejected");
    assert.equal(evRej.args.reasonHash, reasonHash);
    assert.equal((await agreements.agreements(id1)).status, 3n); // Rejected

    const canSig = await offA.signTypedData(
      dom,
      { AgreementDecision: AGREEMENT_TYPES.AgreementDecision },
      { agreementId: id2, termsHash: terms, decision: 3, deadline: FAR }
    );
    const rCan = await (await agreements.connect(nodeA).cancelAgreement(id2, FAR, canSig)).wait();
    assert.ok(rCan.logs.map((l) => agreements.interface.parseLog(l)).some((e) => e.name === "AgreementCancelled"));
    assert.equal((await agreements.agreements(id2)).status, 4n); // Cancelled
  });

  it("T1-CHN09-03: anchorReport + confirmReceipt counts toward maxRuns=2 and emits AgreementFulfilled", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "agr-a3");
    const { owner: ownerB } = await registerNode(registry, nodeB, "agr-b3");
    const offA = officerFor(nodeA.address, "a3");
    const offB = officerFor(nodeB.address, "b3");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const validUntil = (await latestTimestamp(provider)) + 86400n;
    const agId = h("ag-09-03");
    const tpl = h("tpl-09-03");
    const terms = h("terms-09-03");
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

    const r1 = h("rep-1");
    const c1 = h("content-1");
    const sig1 = await offB.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: r1, contentHash: c1, deadline: FAR });
    await (await agreements.connect(nodeB).anchorReport(agId, r1, c1, FAR, sig1)).wait();
    await (await agreements.connect(nodeA).confirmReceipt(agId, r1)).wait();

    let ag = await agreements.agreements(agId);
    assert.equal(ag.confirmed, 1n);
    assert.equal(ag.status, 2n); // Active

    const r2 = h("rep-2");
    const c2 = h("content-2");
    const sig2 = await offB.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: r2, contentHash: c2, deadline: FAR });
    await (await agreements.connect(nodeB).anchorReport(agId, r2, c2, FAR, sig2)).wait();
    const rConf2 = await (await agreements.connect(nodeA).confirmReceipt(agId, r2)).wait();
    const evs2 = rConf2.logs.map((l) => agreements.interface.parseLog(l));
    assert.ok(evs2.some((e) => e.name === "ReceiptConfirmed" && e.args.confirmed === 2n));
    assert.ok(evs2.some((e) => e.name === "AgreementFulfilled" && e.args.confirmed === 2n));

    ag = await agreements.agreements(agId);
    assert.equal(ag.confirmed, 2n);
    assert.equal(ag.status, 5n); // Fulfilled
  });

  it("T1-CHN09-04: disputeReport(computedHash != contentHash) & monotonic anchorAuditHead", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "agr-a4");
    const { owner: ownerB } = await registerNode(registry, nodeB, "agr-b4");
    const offA = officerFor(nodeA.address, "a4");
    const offB = officerFor(nodeB.address, "b4");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const validUntil = (await latestTimestamp(provider)) + 86400n;
    const agId = h("ag-09-04");
    const tpl = h("tpl-09-04");
    const terms = h("terms-09-04");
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

    const rep1 = h("rep-dispute-1");
    const ch1 = h("content-dispute-1");
    const computed = h("tampered-computed-hash");
    const appSig = await offB.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: rep1, contentHash: ch1, deadline: FAR });
    await (await agreements.connect(nodeB).anchorReport(agId, rep1, ch1, FAR, appSig)).wait();

    const rDisp = await (await agreements.connect(nodeA).disputeReport(agId, rep1, computed)).wait();
    const evDisp = rDisp.logs.map((l) => agreements.interface.parseLog(l)).find((e) => e.name === "ReportDisputed");
    assert.equal(evDisp.args.computedHash, computed);
    assert.equal((await agreements.anchors(agId, rep1)).state, 3n); // Disputed
    assert.equal((await agreements.agreements(agId)).confirmed, 0n);

    const h1 = h("audit-head-1");
    const h2 = h("audit-head-2");
    await (await agreements.connect(nodeB).anchorAuditHead(1, h1)).wait();
    const rAud2 = await (await agreements.connect(nodeB).anchorAuditHead(2, h2)).wait();
    assert.ok(rAud2.logs.map((l) => agreements.interface.parseLog(l)).some((e) => e.name === "AuditHeadAnchored" && e.args.index === 2n));
    assert.equal(await agreements.lastAuditIndex(nodeB.address), 2n);
    assert.equal(await agreements.lastAuditHead(nodeB.address), h2);
  });

  // ── F-CHN-08 (instant finality check) ──────────────────────────────────────

  it("T1-CHN08-04: local Hardhat eth_getBlockByNumber('finalized', false) reflects mined tx immediately", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const operator = await fundFreshWallet(deployer, provider);
    const { owner } = await registerNode(registry, operator, "chn08-04");
    const sig = await signSetOfficer(registry, owner, operator.address, officerFor(operator.address).address, true);
    const receipt = await (await registry.connect(operator).setOfficer(officerFor(operator.address).address, true, FAR, sig)).wait();

    const finBlock = await provider.send("eth_getBlockByNumber", ["finalized", false]);
    assert.ok(finBlock && finBlock.number, "finalized block must be returned");
    assert.ok(BigInt(finBlock.number) >= BigInt(receipt.blockNumber));
  });
});
