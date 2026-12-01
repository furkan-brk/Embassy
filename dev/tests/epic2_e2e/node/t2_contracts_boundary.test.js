"use strict";

const { describe, it, before } = require("node:test");
const assert = require("node:assert/strict");
const {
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
  expectCustomError,
  fundFreshWallet,
  latestTimestamp,
  advanceTimeTo,
  advanceTimeBy,
  makeHighSSignature,
} = require("./lib/harness");

describe("Tier 2 — Smart Contract Boundary & Negative Cases (F-CHN-01, F-CHN-07, F-CHN-09)", () => {
  let provider;
  let deployer;

  before(async () => {
    provider = getProvider();
    await ensureRpcReady(provider);
    deployer = hardhatWallet(5, provider);
  });

  // ── F-CHN-01 ───────────────────────────────────────────────────────────────

  it("T2-CHN01-01: deadline == block.timestamp boundary passes vs deadline < block.timestamp reverts SignatureExpired", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const op = await fundFreshWallet(deployer, provider);
    const owner = ownerFor(op.address);
    const enc = h("enc-b01");

    // Disable automine briefly or set exact timestamp for next block
    const baseTs = (await latestTimestamp(provider)) + 100n;
    const expiredSig = await signRegister(registry, owner, op.address, enc, baseTs - 1n, 0n);
    await provider.send("evm_setNextBlockTimestamp", [Number(baseTs)]);
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "A", owner.address, baseTs - 1n, expiredSig),
      registry,
      "SignatureExpired"
    );

    const exactTs = (await latestTimestamp(provider)) + 50n;
    const exactSig = await signRegister(registry, owner, op.address, enc, exactTs, 0n);
    await provider.send("evm_setNextBlockTimestamp", [Number(exactTs)]);
    const rec = await (await registry.connect(op).register(enc, "https://a.invalid/blobs", "A", owner.address, exactTs, exactSig)).wait();
    assert.equal(rec.status, 1);

    // setOfficer expired vs exact
    const off = officerFor(op.address, "b01").address;
    const offTsExpired = (await latestTimestamp(provider)) + 50n;
    const offSigExp = await signSetOfficer(registry, owner, op.address, off, true, offTsExpired - 1n, 1n);
    await provider.send("evm_setNextBlockTimestamp", [Number(offTsExpired)]);
    await expectCustomError(
      registry.connect(op).setOfficer(off, true, offTsExpired - 1n, offSigExp),
      registry,
      "SignatureExpired"
    );

    const offTsExact = (await latestTimestamp(provider)) + 50n;
    const offSigExact = await signSetOfficer(registry, owner, op.address, off, true, offTsExact, 1n);
    await provider.send("evm_setNextBlockTimestamp", [Number(offTsExact)]);
    await (await registry.connect(op).setOfficer(off, true, offTsExact, offSigExact)).wait();

    // freezeNode expired vs exact
    const frTsExp = (await latestTimestamp(provider)) + 50n;
    const frSigExp = await signFreeze(registry, owner, op.address, frTsExp - 1n, 2n);
    await provider.send("evm_setNextBlockTimestamp", [Number(frTsExp)]);
    await expectCustomError(
      registry.connect(deployer).freezeNode(op.address, frTsExp - 1n, frSigExp),
      registry,
      "SignatureExpired"
    );

    const frTsExact = (await latestTimestamp(provider)) + 50n;
    const frSigExact = await signFreeze(registry, owner, op.address, frTsExact, 2n);
    await provider.send("evm_setNextBlockTimestamp", [Number(frTsExact)]);
    await (await registry.connect(deployer).freezeNode(op.address, frTsExact, frSigExact)).wait();
    assert.equal(await registry.frozen(op.address), true);
  });

  it("T2-CHN01-02: high-s malleable, 64-byte truncated, and wrong-owner signatures revert InvalidSignature", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const op = await fundFreshWallet(deployer, provider);
    const owner = ownerFor(op.address);
    const stranger = ethers.Wallet.createRandom();
    const enc = h("enc-b02");

    const validSig = await signRegister(registry, owner, op.address, enc, FAR, 0n);
    const highSSig = makeHighSSignature(validSig);
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "A", owner.address, FAR, highSSig),
      registry,
      "InvalidSignature"
    );

    const truncatedSig = ethers.dataSlice(validSig, 0, 64);
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "A", owner.address, FAR, truncatedSig),
      registry,
      "InvalidSignature"
    );

    const wrongSig = await signRegister(registry, stranger, op.address, enc, FAR, 0n);
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "A", owner.address, FAR, wrongSig),
      registry,
      "InvalidSignature"
    );
    assert.equal(await registry.ownerNonce(op.address), 0n);
  });

  it("T2-CHN01-03: ZeroOwner, OwnerIsOperator, and OwnerMismatch on re-registration", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const op = await fundFreshWallet(deployer, provider);
    const owner1 = ownerFor(op.address);
    const owner2 = ethers.Wallet.createRandom();
    const enc = h("enc-b03");

    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "A", ethers.ZeroAddress, FAR, "0x" + "00".repeat(65)),
      registry,
      "ZeroOwner"
    );
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "A", op.address, FAR, "0x" + "00".repeat(65)),
      registry,
      "OwnerIsOperator"
    );

    await registerNode(registry, op, "b03", owner1);
    await (await registry.connect(op).deregister()).wait();

    const sigOwner2 = await signRegister(registry, owner2, op.address, enc, FAR, 1n);
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "A", owner2.address, FAR, sigOwner2),
      registry,
      "OwnerMismatch"
    );
  });

  it("T2-CHN01-04: displayName (0/64/65/control/UTF-8) & blobEndpoint (0/256/257/control) boundaries", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const op = await fundFreshWallet(deployer, provider);
    const owner = ownerFor(op.address);
    const enc = h("enc-b04");

    // 65-byte displayName -> InvalidDisplayName
    const sig0 = await signRegister(registry, owner, op.address, enc, FAR, 0n);
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "x".repeat(65), owner.address, FAR, sig0),
      registry,
      "InvalidDisplayName"
    );
    // 0-byte displayName -> InvalidDisplayName
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/blobs", "", owner.address, FAR, sig0),
      registry,
      "InvalidDisplayName"
    );
    // control bytes in displayName -> InvalidDisplayName
    for (const bad of ["bad\x00name", "bad\nname", "bad\x7fname"]) {
      await expectCustomError(
        registry.connect(op).register(enc, "https://a.invalid/blobs", bad, owner.address, FAR, sig0),
        registry,
        "InvalidDisplayName"
      );
    }
    // 257-byte endpoint, 0-byte endpoint, control byte endpoint -> InvalidEndpoint
    await expectCustomError(
      registry.connect(op).register(enc, "https://" + "a".repeat(249), "Valid", owner.address, FAR, sig0),
      registry,
      "InvalidEndpoint"
    );
    await expectCustomError(
      registry.connect(op).register(enc, "", "Valid", owner.address, FAR, sig0),
      registry,
      "InvalidEndpoint"
    );
    await expectCustomError(
      registry.connect(op).register(enc, "https://a.invalid/\nblobs", "Valid", owner.address, FAR, sig0),
      registry,
      "InvalidEndpoint"
    );

    // Exact 256B endpoint + 64B UTF-8 displayName pass!
    const ep256 = "https://" + "e".repeat(248);
    assert.equal(Buffer.byteLength(ep256, "utf8"), 256);
    const utf8Name = "Şirket-" + "ğ".repeat(20) + "A".repeat(16); // exact 64 bytes (8 + 40 + 16)
    assert.ok(Buffer.byteLength(utf8Name, "utf8") <= 64);
    await (await registry.connect(op).register(enc, ep256, utf8Name, owner.address, FAR, sig0)).wait();

    // Exact 64B displayName update passes
    const name64 = "n".repeat(64);
    await (await registry.connect(op).updateDisplayName(name64)).wait();
    assert.equal((await registry.nodes(op.address)).displayName, name64);
  });

  it("T2-CHN01-05: InvalidOfficer, ZeroEncKey, RenounceDisabled, EnforcedPause", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const op = await fundFreshWallet(deployer, provider);
    const op2 = await fundFreshWallet(deployer, provider);
    const { owner } = await registerNode(registry, op, "b05");

    await expectCustomError(
      registry.connect(op).setOfficer(ethers.ZeroAddress, true, FAR, "0x" + "00".repeat(65)),
      registry,
      "InvalidOfficer"
    );
    await expectCustomError(
      registry.connect(op).setOfficer(op.address, true, FAR, "0x" + "00".repeat(65)),
      registry,
      "InvalidOfficer"
    );
    await expectCustomError(registry.connect(op).rotateKey(ZERO, false), registry, "ZeroEncKey");
    await expectCustomError(registry.connect(deployer).renounceOwnership(), registry, "RenounceDisabled");

    await (await registry.connect(deployer).pause()).wait();
    const sig2 = await signRegister(registry, ownerFor(op2.address), op2.address, h("k2"), FAR, 0n);
    await expectCustomError(
      registry.connect(op2).register(h("k2"), "https://b.invalid/blobs", "B", ownerFor(op2.address).address, FAR, sig2),
      registry,
      "EnforcedPause"
    );
  });

  it("T2-CHN01-06: frozen node rejections (NodeIsFrozen, UnknownNode, NodeNotActive)", async () => {
    const { registry } = await deployFreshEmbassyStack(deployer);
    const opA = await fundFreshWallet(deployer, provider);
    const unknown = ethers.Wallet.createRandom();
    const { owner } = await registerNode(registry, opA, "b06");

    const freezeSig = await signFreeze(registry, owner, opA.address, FAR);
    await (await registry.connect(deployer).freezeNode(opA.address, FAR, freezeSig)).wait();

    const reregSig = await signRegister(registry, owner, opA.address, h("new-k"), FAR);
    await expectCustomError(
      registry.connect(opA).register(h("new-k"), "https://a.invalid/blobs", "A", owner.address, FAR, reregSig),
      registry,
      "NodeIsFrozen"
    );
    const freezeSig2 = await signFreeze(registry, owner, opA.address, FAR);
    await expectCustomError(
      registry.connect(deployer).freezeNode(opA.address, FAR, freezeSig2),
      registry,
      "NodeIsFrozen"
    );
    await expectCustomError(
      registry.connect(deployer).freezeNode(unknown.address, FAR, freezeSig2),
      registry,
      "UnknownNode"
    );
    await expectCustomError(
      registry.connect(opA).setOfficer(officerFor(opA.address).address, true, FAR, "0x" + "00".repeat(65)),
      registry,
      "NodeNotActive"
    );
    await expectCustomError(registry.connect(opA).rotateKey(h("rk"), false), registry, "NodeNotActive");
    await expectCustomError(registry.connect(opA).deregister(), registry, "NodeNotActive");
  });

  // ── F-CHN-07 ───────────────────────────────────────────────────────────────

  it("T2-CHN07-01: freezeNode blocks all 6 commitment paths on EmbassyJobs with NodeInactive(B)", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jb-a1");
    const { owner: ownerB } = await registerNode(registry, nodeB, "jb-b1");

    const s1 = scopeHash(["t1"]);
    const s2 = scopeHash(["t2"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    const jOpen = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p-open"), h("b-open"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p-open"), h("b-open"), 64)).wait();

    // Propose a pending link before freeze to test counterLink/acceptLink/acceptCounter
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s2)).wait();

    const fSig = await signFreeze(registry, ownerB, nodeB.address, FAR);
    await (await registry.connect(deployer).freezeNode(nodeB.address, FAR, fSig)).wait();

    const checkInactive = (args) => assert.equal(args[0], nodeB.address);
    await expectCustomError(jobs.connect(nodeA).proposeLink(nodeB.address, s2), jobs, "NodeInactive", checkInactive);
    await expectCustomError(jobs.connect(nodeB).counterLink(nodeA.address, s2), jobs, "NodeInactive", checkInactive);
    await expectCustomError(jobs.connect(nodeB).acceptLink(nodeA.address, s2), jobs, "NodeInactive", checkInactive);
    await expectCustomError(jobs.connect(nodeA).createJob(nodeB.address, 1, h("p2"), h("b2"), 64), jobs, "NodeInactive", checkInactive);
    await expectCustomError(jobs.connect(nodeB).acceptJob(jOpen), jobs, "NodeInactive", checkInactive);

    // Also verify acceptCounter reverts NodeInactive when countered before freeze
    const nodeC = await fundFreshWallet(deployer, provider);
    const { owner: ownerC } = await registerNode(registry, nodeC, "jb-c1");
    await (await jobs.connect(nodeA).proposeLink(nodeC.address, s1)).wait();
    await (await jobs.connect(nodeC).counterLink(nodeA.address, s2)).wait();
    const fSigC = await signFreeze(registry, ownerC, nodeC.address, FAR);
    await (await registry.connect(deployer).freezeNode(nodeC.address, FAR, fSigC)).wait();
    await expectCustomError(
      jobs.connect(nodeA).acceptCounter(nodeC.address, s2),
      jobs,
      "NodeInactive",
      (args) => assert.equal(args[0], nodeC.address)
    );
  });

  it("T2-CHN07-02: frozen node can still close in-flight jobs and revoke links", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jb-a2");
    const { owner: ownerB } = await registerNode(registry, nodeB, "jb-b2");

    const s1 = scopeHash(["t1"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    const jOpen1 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p1"), h("b1"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p1"), h("b1"), 64)).wait();
    const jOpen2 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p2"), h("b2"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p2"), h("b2"), 64)).wait();
    const jAcc = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p3"), h("b3"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p3"), h("b3"), 64)).wait();
    await (await jobs.connect(nodeB).acceptJob(jAcc)).wait();

    const fSig = await signFreeze(registry, ownerB, nodeB.address, FAR);
    await (await registry.connect(deployer).freezeNode(nodeB.address, FAR, fSig)).wait();

    await (await jobs.connect(nodeB).rejectJob(jOpen1, 5)).wait();
    await (await jobs.connect(nodeA).cancelJob(jOpen2)).wait();
    await (await jobs.connect(nodeB).completeJob(jAcc, h("res"), h("rb"), 256, true)).wait();
    await (await jobs.connect(nodeB).revokeLink(nodeA.address, nodeB.address)).wait();

    assert.equal((await jobs.jobs(jOpen1)).state, 3n);
    assert.equal((await jobs.jobs(jOpen2)).state, 4n);
    assert.equal((await jobs.jobs(jAcc)).state, 5n);
    assert.equal((await jobs.links(nodeA.address, nodeB.address)).state, 2n); // Revoked
  });

  it("T2-CHN07-03: pre-revoke Open job stays unacceptable after link re-activation (revokedAtVersion)", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jb-a3");
    await registerNode(registry, nodeB, "jb-b3");

    const s1 = scopeHash(["t1"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    const jOld = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("pold"), h("bold"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("pold"), h("bold"), 64)).wait();

    await (await jobs.connect(nodeB).revokeLink(nodeA.address, nodeB.address)).wait();
    assert.equal(await jobs.revokedAtVersion(nodeA.address, nodeB.address), 2n);

    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();
    assert.equal((await jobs.links(nodeA.address, nodeB.address)).version, 3n);

    await expectCustomError(jobs.connect(nodeB).acceptJob(jOld), jobs, "LinkNotActive");
  });

  it("T2-CHN07-04: createJob with stale toKeyVersion reverts StaleKeyVersion(1, 2)", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jb-a4");
    await registerNode(registry, nodeB, "jb-b4");

    const s1 = scopeHash(["t1"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    await (await registry.connect(nodeB).rotateKey(h("new-k-b4"), true)).wait();
    await expectCustomError(
      jobs.connect(nodeA).createJob(nodeB.address, 1, h("p"), h("b"), 64),
      jobs,
      "StaleKeyVersion",
      (args) => {
        assert.equal(args[0], 1n);
        assert.equal(args[1], 2n);
      }
    );
  });

  it("T2-CHN07-05: acceptLink after front-run re-proposal reverts ScopeMismatch(scope1, scope2)", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jb-a5");
    await registerNode(registry, nodeB, "jb-b5");

    const s1 = scopeHash(["t1"]);
    const s2 = scopeHash(["t2"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s2)).wait();

    await expectCustomError(
      jobs.connect(nodeB).acceptLink(nodeA.address, s1),
      jobs,
      "ScopeMismatch",
      (args) => {
        assert.equal(args[0], s1);
        assert.equal(args[1], s2);
      }
    );
  });

  it("T2-CHN07-06: EmbassyJobs paused() blocks commitments, keeps closing & setGrant open, disables renounceOwnership", async () => {
    const { registry, jobs } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeA, "jb-a6");
    await registerNode(registry, nodeB, "jb-b6");

    const s1 = scopeHash(["t1"]);
    await (await jobs.connect(nodeA).proposeLink(nodeB.address, s1)).wait();
    await (await jobs.connect(nodeB).acceptLink(nodeA.address, s1)).wait();

    const jOpen1 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p1"), h("b1"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p1"), h("b1"), 64)).wait();
    const jOpen2 = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p2"), h("b2"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p2"), h("b2"), 64)).wait();
    const jAcc = await jobs.connect(nodeA).createJob.staticCall(nodeB.address, 1, h("p3"), h("b3"), 64);
    await (await jobs.connect(nodeA).createJob(nodeB.address, 1, h("p3"), h("b3"), 64)).wait();
    await (await jobs.connect(nodeB).acceptJob(jAcc)).wait();

    await (await jobs.connect(deployer).pause()).wait();

    await expectCustomError(jobs.connect(nodeA).proposeLink(nodeB.address, scopeHash(["t2"])), jobs, "EnforcedPause");
    await expectCustomError(jobs.connect(nodeA).createJob(nodeB.address, 1, h("p4"), h("b4"), 64), jobs, "EnforcedPause");
    await expectCustomError(jobs.connect(nodeB).acceptJob(jOpen1), jobs, "EnforcedPause");
    await expectCustomError(jobs.connect(deployer).renounceOwnership(), jobs, "RenounceDisabled");

    await (await jobs.connect(nodeB).setGrant(nodeA.address, scopeHash(["g1"]))).wait();
    await (await jobs.connect(nodeB).rejectJob(jOpen1, 1)).wait();
    await (await jobs.connect(nodeA).cancelJob(jOpen2)).wait();
    await (await jobs.connect(nodeB).completeJob(jAcc, h("r"), h("rb"), 64, true)).wait();
    await (await jobs.connect(nodeA).revokeLink(nodeA.address, nodeB.address)).wait();
  });

  // ── F-CHN-09 ───────────────────────────────────────────────────────────────

  it("T2-CHN09-01: K-04 no-grace anchorReport reverts at block.timestamp == validUntil; confirmReceipt after validUntil succeeds", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "ab-a1");
    const { owner: ownerB } = await registerNode(registry, nodeB, "ab-b1");
    const offA = officerFor(nodeA.address, "ab-a1");
    const offB = officerFor(nodeB.address, "ab-b1");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const now = await latestTimestamp(provider);
    const validUntil = now + 200n;
    const agId = h("ag-b09-01");
    const tpl = h("tpl-b09-01");
    const terms = h("terms-b09-01");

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

    // Anchor r0 before expiry
    const r0 = h("r0");
    const c0 = h("c0");
    const sig0 = await offB.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: r0, contentHash: c0, deadline: FAR });
    await (await agreements.connect(nodeB).anchorReport(agId, r0, c0, FAR, sig0)).wait();

    // Pre-sign r1 before expiry, then advance exact timestamp to validUntil
    const r1 = h("r1");
    const c1 = h("c1");
    const sig1 = await offB.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: r1, contentHash: c1, deadline: FAR });

    await advanceTimeTo(provider, validUntil);
    await expectCustomError(
      agreements.connect(nodeB).anchorReport(agId, r1, c1, FAR, sig1),
      agreements,
      "AgreementNotActive"
    );

    // confirmReceipt at validUntil + 100 succeeds
    await advanceTimeTo(provider, validUntil + 100n);
    await (await agreements.connect(nodeA).confirmReceipt(agId, r0)).wait();
    assert.equal((await agreements.agreements(agId)).confirmed, 1n);
  });

  it("T2-CHN09-02: proposeAgreement validation errors (ZeroAgreementId, SelfAgreement, NodeInactive, ZeroHash, InvalidValidity, ZeroMaxRuns, AgreementExists)", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const nodeF = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "ab-a2");
    await registerNode(registry, nodeB, "ab-b2");
    const { owner: ownerF } = await registerNode(registry, nodeF, "ab-f2");
    const offA = officerFor(nodeA.address, "ab-a2");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);

    const fSig = await signFreeze(registry, ownerF, nodeF.address, FAR);
    await (await registry.connect(deployer).freezeNode(nodeF.address, FAR, fSig)).wait();

    const dom = await agreementsDomain(agreements);
    const now = await latestTimestamp(provider);
    const validUntil = now + 1000n;
    const agId = h("ag-b09-02");
    const tpl = h("tpl-b09-02");
    const terms = h("terms-b09-02");
    const dummySig = "0x" + "00".repeat(65);

    await expectCustomError(agreements.connect(nodeA).proposeAgreement(ZERO, nodeB.address, tpl, terms, validUntil, 1, FAR, dummySig), agreements, "ZeroAgreementId");
    await expectCustomError(agreements.connect(nodeA).proposeAgreement(agId, nodeA.address, tpl, terms, validUntil, 1, FAR, dummySig), agreements, "SelfAgreement");
    await expectCustomError(
      agreements.connect(nodeA).proposeAgreement(agId, nodeF.address, tpl, terms, validUntil, 1, FAR, dummySig),
      agreements,
      "NodeInactive",
      (args) => assert.equal(args[0], nodeF.address)
    );
    await expectCustomError(agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, ZERO, terms, validUntil, 1, FAR, dummySig), agreements, "ZeroHash");
    await expectCustomError(agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, ZERO, validUntil, 1, FAR, dummySig), agreements, "ZeroHash");
    await expectCustomError(agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, now, 1, FAR, dummySig), agreements, "InvalidValidity");
    await expectCustomError(agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, validUntil, 0, FAR, dummySig), agreements, "ZeroMaxRuns");

    const propSig = await offA.signTypedData(
      dom,
      { ProposeAgreement: AGREEMENT_TYPES.ProposeAgreement },
      { agreementId: agId, requester: nodeA.address, provider: nodeB.address, templateHash: tpl, termsHash: terms, validUntil, maxRuns: 1, deadline: FAR }
    );
    await (await agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, validUntil, 1, FAR, propSig)).wait();
    await expectCustomError(
      agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, validUntil, 1, FAR, propSig),
      agreements,
      "AgreementExists"
    );
  });

  it("T2-CHN09-03: anchorReport ADR-K02 check order (WrongParty -> SignatureExpired -> InvalidSignature -> NotOfficer -> ReportExists)", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "ab-a3");
    const { owner: ownerB } = await registerNode(registry, nodeB, "ab-b3");
    const offA = officerFor(nodeA.address, "ab-a3");
    const offB = officerFor(nodeB.address, "ab-b3");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const now = await latestTimestamp(provider);
    const validUntil = now + 5000n;
    const agId = h("ag-b09-03");
    const tpl = h("tpl-b09-03");
    const terms = h("terms-b09-03");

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

    const r1 = h("rep-order-1");
    const c1 = h("ch-order-1");
    const validSig = await offB.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: r1, contentHash: c1, deadline: FAR });

    // (a) WrongParty (even with invalid sig)
    await expectCustomError(agreements.connect(nodeA).anchorReport(agId, r1, c1, 1n, "0x00"), agreements, "WrongParty");
    // (b) SignatureExpired (even with invalid sig)
    await expectCustomError(agreements.connect(nodeB).anchorReport(agId, r1, c1, now - 1n, "0x00"), agreements, "SignatureExpired");
    // (c) InvalidSignature (high-s)
    await expectCustomError(agreements.connect(nodeB).anchorReport(agId, r1, c1, FAR, makeHighSSignature(validSig)), agreements, "InvalidSignature");
    // (d) NotOfficer (offA signing for nodeB)
    const offASig = await offA.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: r1, contentHash: c1, deadline: FAR });
    await expectCustomError(
      agreements.connect(nodeB).anchorReport(agId, r1, c1, FAR, offASig),
      agreements,
      "NotOfficer",
      (args) => assert.equal(args[0], offA.address)
    );
    // (e) Valid anchor, then duplicate ReportExists
    await (await agreements.connect(nodeB).anchorReport(agId, r1, c1, FAR, validSig)).wait();
    await expectCustomError(agreements.connect(nodeB).anchorReport(agId, r1, c1, FAR, validSig), agreements, "ReportExists");
  });

  it("T2-CHN09-04: disputeReport (HashMatches, ReportNotAnchored) and confirmReceipt (WrongParty)", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "ab-a4");
    const { owner: ownerB } = await registerNode(registry, nodeB, "ab-b4");
    const offA = officerFor(nodeA.address, "ab-a4");
    const offB = officerFor(nodeB.address, "ab-b4");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const validUntil = (await latestTimestamp(provider)) + 5000n;
    const agId = h("ag-b09-04");
    const tpl = h("tpl-b09-04");
    const terms = h("terms-b09-04");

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

    const r1 = h("r1");
    const c1 = h("c1");
    const r2 = h("r2");
    const sig1 = await offB.signTypedData(dom, { ReportApproval: AGREEMENT_TYPES.ReportApproval }, { agreementId: agId, reportId: r1, contentHash: c1, deadline: FAR });
    await (await agreements.connect(nodeB).anchorReport(agId, r1, c1, FAR, sig1)).wait();

    await expectCustomError(agreements.connect(nodeA).disputeReport(agId, r1, c1), agreements, "HashMatches");
    await expectCustomError(agreements.connect(nodeA).disputeReport(agId, r2, h("other")), agreements, "ReportNotAnchored");
    await expectCustomError(agreements.connect(nodeB).confirmReceipt(agId, r1), agreements, "WrongParty");
  });

  it("T2-CHN09-05: 14-day CANCEL_WINDOW mutual cancellation & CancellationPending enforcement", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "ab-a5");
    const { owner: ownerB } = await registerNode(registry, nodeB, "ab-b5");
    const offA = officerFor(nodeA.address, "ab-a5");
    const offB = officerFor(nodeB.address, "ab-b5");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    const now = await latestTimestamp(provider);
    const validUntil = now + 60n * 86400n;
    const agId = h("ag-b09-05");
    const tpl = h("tpl-b09-05");
    const terms = h("terms-b09-05");

    const propSig = await offA.signTypedData(
      dom,
      { ProposeAgreement: AGREEMENT_TYPES.ProposeAgreement },
      { agreementId: agId, requester: nodeA.address, provider: nodeB.address, templateHash: tpl, termsHash: terms, validUntil, maxRuns: 5, deadline: FAR }
    );
    await (await agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, validUntil, 5, FAR, propSig)).wait();
    const accSig = await offB.signTypedData(
      dom,
      { AgreementDecision: AGREEMENT_TYPES.AgreementDecision },
      { agreementId: agId, termsHash: terms, decision: 1, deadline: FAR }
    );
    await (await agreements.connect(nodeB).acceptAgreement(agId, FAR, accSig)).wait();

    const sigA = await offA.signTypedData(dom, { AgreementDecision: AGREEMENT_TYPES.AgreementDecision }, { agreementId: agId, termsHash: terms, decision: 4, deadline: FAR });
    const sigB = await offB.signTypedData(dom, { AgreementDecision: AGREEMENT_TYPES.AgreementDecision }, { agreementId: agId, termsHash: terms, decision: 4, deadline: FAR });

    await (await agreements.connect(nodeA).requestCancellation(agId, FAR, sigA)).wait();
    await advanceTimeBy(provider, 86400); // +1 day
    await expectCustomError(agreements.connect(nodeA).requestCancellation(agId, FAR, sigA), agreements, "CancellationPending");

    // Advance past 14-day window (14*86400 + 5s from first request)
    await advanceTimeBy(provider, 14 * 86400 + 5);
    await (await agreements.connect(nodeB).requestCancellation(agId, FAR, sigB)).wait();
    assert.equal((await agreements.agreements(agId)).status, 2n); // still Active (ADR-K16)

    // Within 14 days from B's request, A confirms
    await advanceTimeBy(provider, 3600);
    const rCan = await (await agreements.connect(nodeA).requestCancellation(agId, FAR, sigA)).wait();
    assert.ok(rCan.logs.map((l) => agreements.interface.parseLog(l)).some((e) => e.name === "AgreementCancelled"));
    assert.equal((await agreements.agreements(agId)).status, 4n); // Cancelled
  });
});
