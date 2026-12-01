"use strict";

const { describe, it, before } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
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
  officerFor,
  AGREEMENT_TYPES,
  agreementsDomain,
  registerNode,
  addOfficer,
  expectCustomError,
  fundFreshWallet,
  latestTimestamp,
} = require("./lib/harness");

describe("Tier 1/2/3 — EIP-712 Cross-Language Vectors & AuditHead Boundary (F-CHN-09)", () => {
  let provider;
  let deployer;
  let vectors;

  before(async () => {
    provider = getProvider();
    await ensureRpcReady(provider);
    deployer = hardhatWallet(12, provider);
    const vecPath = path.join(CONTRACTS_DIR, "test", "vectors", "eip712.json");
    vectors = JSON.parse(fs.readFileSync(vecPath, "utf8"));
  });

  it("T1-CHN09-05 (JS/Solidity): all 13 eip712.json vectors match ethers TypedDataEncoder and recover exact signers", () => {
    assert.ok(vectors.vectors.length >= 13, `expected >= 13 vectors, got ${vectors.vectors.length}`);
    for (const v of vectors.vectors) {
      const enc = ethers.TypedDataEncoder.from(v.types);
      assert.equal(enc.encodeType(v.primaryType), v.encodeType, `encodeType mismatch for ${v.name}`);
      assert.equal(ethers.keccak256(ethers.toUtf8Bytes(v.encodeType)), v.typeHash, `typeHash mismatch for ${v.name}`);
      assert.equal(ethers.TypedDataEncoder.hashDomain(v.domain), v.domainSeparator, `domainSeparator mismatch for ${v.name}`);
      assert.equal(enc.hashStruct(v.primaryType, v.message), v.structHash, `structHash mismatch for ${v.name}`);
      const digest = ethers.TypedDataEncoder.hash(v.domain, v.types, v.message);
      assert.equal(digest, v.digest, `digest mismatch for ${v.name}`);
      assert.equal(ethers.recoverAddress(digest, v.signature), v.signer, `signer recovery mismatch for ${v.name}`);
    }
  });

  it("T2-CHN09-06 (Contract + JS): anchorAuditHead non-increasing/zeroHash reverts; tampered domain/field diverges digest", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeB = await fundFreshWallet(deployer, provider);
    await registerNode(registry, nodeB, "b09-06");

    await (await agreements.connect(nodeB).anchorAuditHead(5, h("head-5"))).wait();
    await expectCustomError(agreements.connect(nodeB).anchorAuditHead(5, h("head-5b")), agreements, "InvalidAuditIndex");
    await expectCustomError(agreements.connect(nodeB).anchorAuditHead(4, h("head-4")), agreements, "InvalidAuditIndex");
    await expectCustomError(agreements.connect(nodeB).anchorAuditHead(6, ZERO), agreements, "ZeroHash");

    // Tampered domain / reportId diverges from canonical digest
    const ra = vectors.vectors.find((v) => v.name === "report_approval");
    assert.ok(ra);
    const tamperedDomain = { ...ra.domain, chainId: ra.domain.chainId + 1 };
    const dBadChain = ethers.TypedDataEncoder.hash(tamperedDomain, ra.types, ra.message);
    assert.notEqual(dBadChain, ra.digest);

    const tamperedMsg = { ...ra.message, reportId: h("tampered-report") };
    const dBadMsg = ethers.TypedDataEncoder.hash(ra.domain, ra.types, tamperedMsg);
    assert.notEqual(dBadMsg, ra.digest);
  });

  it("T3-PAIR-07 (JS/Solidity live-chain): ReportApproval signed against live deployed chainId 31337 is accepted on-chain", async () => {
    const { registry, agreements } = await deployFreshEmbassyStack(deployer);
    const nodeA = await fundFreshWallet(deployer, provider);
    const nodeB = await fundFreshWallet(deployer, provider);
    const { owner: ownerA } = await registerNode(registry, nodeA, "p07-a");
    const { owner: ownerB } = await registerNode(registry, nodeB, "p07-b");
    const offA = officerFor(nodeA.address, "p07a");
    const offB = officerFor(nodeB.address, "p07b");
    await addOfficer(registry, nodeA, ownerA, offA.address, true);
    await addOfficer(registry, nodeB, ownerB, offB.address, true);

    const dom = await agreementsDomain(agreements);
    assert.equal(await agreements.domainSeparator(), ethers.TypedDataEncoder.hashDomain(dom));

    const validUntil = (await latestTimestamp(provider)) + 86400n;
    const agId = h("p07-ag");
    const tpl = h("p07-tpl");
    const terms = h("p07-terms");
    const propSig = await offA.signTypedData(
      dom,
      { ProposeAgreement: AGREEMENT_TYPES.ProposeAgreement },
      { agreementId: agId, requester: nodeA.address, provider: nodeB.address, templateHash: tpl, termsHash: terms, validUntil, maxRuns: 1, deadline: FAR }
    );
    await (await agreements.connect(nodeA).proposeAgreement(agId, nodeB.address, tpl, terms, validUntil, 1, FAR, propSig)).wait();
    const accSig = await offB.signTypedData(
      dom,
      { AgreementDecision: AGREEMENT_TYPES.AgreementDecision },
      { agreementId: agId, termsHash: terms, decision: 1, deadline: FAR }
    );
    await (await agreements.connect(nodeB).acceptAgreement(agId, FAR, accSig)).wait();

    const repId = h("p07-rep");
    const contentHash = h("p07-content");
    const appSig = await offB.signTypedData(
      dom,
      { ReportApproval: AGREEMENT_TYPES.ReportApproval },
      { agreementId: agId, reportId: repId, contentHash, deadline: FAR }
    );
    const r = await (await agreements.connect(nodeB).anchorReport(agId, repId, contentHash, FAR, appSig)).wait();
    const ev = r.logs.map((l) => agreements.interface.parseLog(l)).find((e) => e.name === "ReportAnchored");
    assert.equal(ev.args.officer, offB.address);
  });
});
