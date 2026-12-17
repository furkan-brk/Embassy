// EmbassyAgreements v1 (ADR-K02 §2.2, F-CHN-09): officer-signed agreement lifecycle,
// report anchors, receipts, disputes and audit heads.
const { expect } = require("chai");
const { ethers } = require("hardhat");
const { time } = require("@nomicfoundation/hardhat-network-helpers");
const {
  h, FAR, AGREEMENT_TYPES, agreementsDomain, ownerFor, registerNode, addOfficer, signFreeze,
} = require("./helpers/embassy");

// Status { None, Proposed, Active, Rejected, Cancelled, Fulfilled }
const S = { None: 0n, Proposed: 1n, Active: 2n, Rejected: 3n, Cancelled: 4n, Fulfilled: 5n };
// AnchorState { None, Anchored, Confirmed, Disputed }
const A_ = { None: 0n, Anchored: 1n, Confirmed: 2n, Disputed: 3n };
const DAY = 24n * 3600n;

describe("EmbassyAgreements", function () {
  let registry, agreements, admin, req, prov, other, offReq, offProv, stranger;
  let domain, validUntil;
  const ID = h("agreement-1");
  const TEMPLATE = h("template");
  const TERMS = h("terms");
  const R1 = h("report-1");
  const C1 = h("content-1");

  async function sign(signer, type, message) {
    return signer.signTypedData(domain, { [type]: AGREEMENT_TYPES[type] }, message);
  }
  const proposeMsg = (o = {}) => ({
    agreementId: ID, requester: req.address, provider: prov.address, templateHash: TEMPLATE,
    termsHash: TERMS, validUntil, maxRuns: 2, deadline: FAR, ...o,
  });
  async function propose(o = {}, signer = offReq, caller = req) {
    const m = proposeMsg(o);
    const sig = await sign(signer, "ProposeAgreement", m);
    return agreements.connect(caller).proposeAgreement(
      m.agreementId, m.provider, m.templateHash, m.termsHash, m.validUntil, m.maxRuns, m.deadline, sig);
  }
  async function decisionSig(signer, decision, id = ID, terms = TERMS, deadline = FAR) {
    return sign(signer, "AgreementDecision", { agreementId: id, termsHash: terms, decision, deadline });
  }
  async function accept(signer = offProv, caller = prov) {
    return agreements.connect(caller).acceptAgreement(ID, FAR, await decisionSig(signer, 1));
  }
  async function approvalSig(signer, reportId, contentHash, deadline = FAR, id = ID) {
    return sign(signer, "ReportApproval", { agreementId: id, reportId, contentHash, deadline });
  }
  async function anchor(reportId = R1, contentHash = C1, signer = offProv, caller = prov) {
    return agreements.connect(caller).anchorReport(ID, reportId, contentHash, FAR,
      await approvalSig(signer, reportId, contentHash));
  }

  beforeEach(async function () {
    [admin, req, prov, other, offReq, offProv, stranger] = await ethers.getSigners();
    registry = await (await ethers.getContractFactory("EmbassyRegistry")).deploy(admin.address);
    agreements = await (await ethers.getContractFactory("EmbassyAgreements"))
      .deploy(await registry.getAddress(), admin.address);
    for (const [n, tag] of [[req, "req"], [prov, "prov"], [other, "other"]]) await registerNode(registry, n, tag);
    await addOfficer(registry, req, offReq.address);
    await addOfficer(registry, prov, offProv.address);
    domain = await agreementsDomain(agreements);
    validUntil = BigInt(await time.latest()) + 30n * DAY;
  });

  describe("deployment", function () {
    it("needs a registry contract", async function () {
      const F = await ethers.getContractFactory("EmbassyAgreements");
      await expect(F.deploy(stranger.address, admin.address))
        .to.be.revertedWithCustomError(agreements, "NotAContract").withArgs(stranger.address);
    });

    it("domain is EmbassyAgreements / 1 and type hashes match the ADR", async function () {
      expect(await agreements.domainSeparator()).to.equal(ethers.TypedDataEncoder.hashDomain(domain));
      const enc = (t) => ethers.keccak256(ethers.toUtf8Bytes(
        ethers.TypedDataEncoder.from({ [t]: AGREEMENT_TYPES[t] }).encodeType(t)));
      expect(await agreements.PROPOSE_AGREEMENT_TYPEHASH()).to.equal(enc("ProposeAgreement"));
      expect(await agreements.AGREEMENT_DECISION_TYPEHASH()).to.equal(enc("AgreementDecision"));
      expect(await agreements.REPORT_APPROVAL_TYPEHASH()).to.equal(enc("ReportApproval"));
      expect(await agreements.REPORT_APPROVAL_TYPEHASH()).to.equal(ethers.keccak256(ethers.toUtf8Bytes(
        "ReportApproval(bytes32 agreementId,bytes32 reportId,bytes32 contentHash,uint256 deadline)")));
    });

    it("renounceOwnership is disabled and pause/unpause are owner-only", async function () {
      await expect(agreements.renounceOwnership()).to.be.revertedWithCustomError(agreements, "RenounceDisabled");
      await expect(agreements.connect(stranger).pause())
        .to.be.revertedWithCustomError(agreements, "OwnableUnauthorizedAccount");
      await agreements.connect(admin).pause();
      await expect(agreements.connect(stranger).unpause())
        .to.be.revertedWithCustomError(agreements, "OwnableUnauthorizedAccount");
      await expect(agreements.connect(admin).unpause()).to.emit(agreements, "Unpaused");
      await expect(propose()).to.emit(agreements, "AgreementProposed");
    });
  });

  describe("proposeAgreement", function () {
    it("stores the agreement and names the signing officer", async function () {
      await expect(propose())
        .to.emit(agreements, "AgreementProposed")
        .withArgs(ID, req.address, prov.address, TEMPLATE, TERMS, validUntil, 2, offReq.address);
      const a = await agreements.agreements(ID);
      expect(a.requester).to.equal(req.address);
      expect(a.provider).to.equal(prov.address);
      expect(a.status).to.equal(S.Proposed);
      expect(await agreements.isActive(ID)).to.be.false;
    });

    it("rejects bad inputs", async function () {
      await expect(propose({ agreementId: ethers.ZeroHash })).to.be.revertedWithCustomError(agreements, "ZeroAgreementId");
      await expect(propose({ provider: req.address })).to.be.revertedWithCustomError(agreements, "SelfAgreement");
      await expect(propose({ provider: stranger.address }))
        .to.be.revertedWithCustomError(agreements, "NodeInactive").withArgs(stranger.address);
      await expect(propose({ termsHash: ethers.ZeroHash })).to.be.revertedWithCustomError(agreements, "ZeroHash");
      await expect(propose({ templateHash: ethers.ZeroHash })).to.be.revertedWithCustomError(agreements, "ZeroHash");
      const now = BigInt(await time.latest());
      await expect(propose({ validUntil: now })).to.be.revertedWithCustomError(agreements, "InvalidValidity");
      await expect(propose({ maxRuns: 0 })).to.be.revertedWithCustomError(agreements, "ZeroMaxRuns");
      await propose();
      await expect(propose()).to.be.revertedWithCustomError(agreements, "AgreementExists");
    });

    it("only an active node, signed by one of ITS officers", async function () {
      await expect(propose({}, offReq, stranger))
        .to.be.revertedWithCustomError(agreements, "NodeInactive").withArgs(stranger.address);
      await expect(propose({}, offProv)) // provider's officer signs for the requester
        .to.be.revertedWithCustomError(agreements, "NotOfficer").withArgs(offProv.address);
      await expect(propose({}, req)) // the operator itself is no officer
        .to.be.revertedWithCustomError(agreements, "NotOfficer").withArgs(req.address);
      await addOfficer(registry, req, offReq.address, false); // revoked
      await expect(propose()).to.be.revertedWithCustomError(agreements, "NotOfficer").withArgs(offReq.address);
    });

    it("the signature covers every field and has a deadline", async function () {
      const m = proposeMsg();
      const sig = await sign(offReq, "ProposeAgreement", m);
      // maxRuns changed after signing → a different signer recovers
      await expect(agreements.connect(req).proposeAgreement(ID, prov.address, TEMPLATE, TERMS, validUntil, 3, FAR, sig))
        .to.be.revertedWithCustomError(agreements, "NotOfficer");
      const past = BigInt(await time.latest()) - 1n;
      await expect(propose({ deadline: past })).to.be.revertedWithCustomError(agreements, "SignatureExpired");
      await expect(agreements.connect(req).proposeAgreement(ID, prov.address, TEMPLATE, TERMS, validUntil, 2, FAR, "0x00"))
        .to.be.revertedWithCustomError(agreements, "InvalidSignature");
    });

    it("is blocked while paused", async function () {
      await agreements.connect(admin).pause();
      await expect(propose()).to.be.revertedWithCustomError(agreements, "EnforcedPause");
    });
  });

  describe("accept / reject / cancel", function () {
    beforeEach(async function () { await propose(); });

    it("provider officer accepts → Active", async function () {
      await expect(accept()).to.emit(agreements, "AgreementAccepted").withArgs(ID, prov.address, offProv.address);
      expect((await agreements.agreements(ID)).status).to.equal(S.Active);
      expect(await agreements.isActive(ID)).to.be.true;
      await expect(accept()).to.be.revertedWithCustomError(agreements, "InvalidState");
    });

    it("only the provider, only its officer, only the signed decision", async function () {
      await expect(accept(offProv, req)).to.be.revertedWithCustomError(agreements, "WrongParty");
      await expect(accept(offReq)).to.be.revertedWithCustomError(agreements, "NotOfficer").withArgs(offReq.address);
      // a reject signature cannot be used to accept
      const rejectSig = await decisionSig(offProv, 2);
      await expect(agreements.connect(prov).acceptAgreement(ID, FAR, rejectSig))
        .to.be.revertedWithCustomError(agreements, "NotOfficer");
      // a decision for another agreement
      const otherSig = await decisionSig(offProv, 1, h("other"));
      await expect(agreements.connect(prov).acceptAgreement(ID, FAR, otherSig))
        .to.be.revertedWithCustomError(agreements, "NotOfficer");
      await expect(agreements.connect(prov).acceptAgreement(h("unknown"), FAR, await decisionSig(offProv, 1, h("unknown"))))
        .to.be.revertedWithCustomError(agreements, "WrongParty");
    });

    it("cannot accept after validUntil", async function () {
      await time.increaseTo(validUntil);
      await expect(accept()).to.be.revertedWithCustomError(agreements, "AgreementNotActive");
    });

    it("cannot accept while paused, but can reject", async function () {
      await agreements.connect(admin).pause();
      await expect(accept()).to.be.revertedWithCustomError(agreements, "EnforcedPause");
      await expect(agreements.connect(prov).rejectAgreement(ID, h("why"), FAR, await decisionSig(offProv, 2)))
        .to.emit(agreements, "AgreementRejected").withArgs(ID, prov.address, offProv.address, h("why"));
      expect((await agreements.agreements(ID)).status).to.equal(S.Rejected);
    });

    it("requester withdraws a Proposed agreement, not an Active one", async function () {
      await expect(agreements.connect(prov).cancelAgreement(ID, FAR, await decisionSig(offProv, 3)))
        .to.be.revertedWithCustomError(agreements, "WrongParty");
      await expect(agreements.connect(req).cancelAgreement(ID, FAR, await decisionSig(offReq, 3)))
        .to.emit(agreements, "AgreementCancelled").withArgs(ID, req.address, offReq.address);
      await expect(accept()).to.be.revertedWithCustomError(agreements, "InvalidState");
    });

    it("reject only works on a Proposed agreement", async function () {
      await accept();
      await expect(agreements.connect(prov).rejectAgreement(ID, h("late"), FAR, await decisionSig(offProv, 2)))
        .to.be.revertedWithCustomError(agreements, "InvalidState");
    });

    it("cancel of an Active agreement needs requestCancellation", async function () {
      await accept();
      await expect(agreements.connect(req).cancelAgreement(ID, FAR, await decisionSig(offReq, 3)))
        .to.be.revertedWithCustomError(agreements, "InvalidState");
    });

    it("a frozen provider can no longer accept", async function () {
      await registry.freezeNode(prov.address, FAR, await signFreeze(registry, ownerFor(prov), prov.address));
      await expect(accept()).to.be.revertedWithCustomError(agreements, "NodeInactive").withArgs(prov.address);
    });
  });

  describe("requestCancellation (14-day mutual)", function () {
    beforeEach(async function () { await propose(); await accept(); });
    const reqCancel = async (caller, officer) =>
      agreements.connect(caller).requestCancellation(ID, FAR, await decisionSig(officer, 4));

    it("both sides within 14 days → Cancelled", async function () {
      await expect(reqCancel(req, offReq)).to.emit(agreements, "CancellationRequested").withArgs(ID, req.address, offReq.address);
      expect(await agreements.isActive(ID)).to.be.true;
      await expect(reqCancel(req, offReq)).to.be.revertedWithCustomError(agreements, "CancellationPending");
      await time.increase(13n * DAY);
      await expect(reqCancel(prov, offProv)).to.emit(agreements, "AgreementCancelled").withArgs(ID, prov.address, offProv.address);
      expect((await agreements.agreements(ID)).status).to.equal(S.Cancelled);
      await expect(reqCancel(req, offReq)).to.be.revertedWithCustomError(agreements, "InvalidState");
    });

    it("a request older than 14 days does not count", async function () {
      await reqCancel(req, offReq);
      await time.increase(14n * DAY + 1n);
      await expect(reqCancel(prov, offProv)).to.not.emit(agreements, "AgreementCancelled");
      expect(await agreements.isActive(ID)).to.be.true;
      await reqCancel(req, offReq); // requester's renewed request (window expired) completes it
      expect((await agreements.agreements(ID)).status).to.equal(S.Cancelled);
    });

    it("strangers and wrong officers are refused", async function () {
      await expect(reqCancel(other, offReq)).to.be.revertedWithCustomError(agreements, "WrongParty");
      await expect(reqCancel(req, offProv)).to.be.revertedWithCustomError(agreements, "NotOfficer").withArgs(offProv.address);
    });
  });

  describe("reports", function () {
    beforeEach(async function () { await propose(); await accept(); });

    it("anchorReport stores the anchor and the approving officer", async function () {
      await expect(anchor()).to.emit(agreements, "ReportAnchored").withArgs(ID, R1, prov.address, C1, offProv.address);
      const an = await agreements.anchors(ID, R1);
      expect(an.contentHash).to.equal(C1);
      expect(an.officer).to.equal(offProv.address);
      expect(an.state).to.equal(A_.Anchored);
      await expect(anchor()).to.be.revertedWithCustomError(agreements, "ReportExists");
    });

    it("approval is bound to reportId and contentHash (K-11) and to the provider's officer", async function () {
      const sig = await approvalSig(offProv, R1, C1);
      await expect(agreements.connect(prov).anchorReport(ID, R1, h("tampered"), FAR, sig))
        .to.be.revertedWithCustomError(agreements, "NotOfficer");
      await expect(agreements.connect(prov).anchorReport(ID, h("report-2"), C1, FAR, sig))
        .to.be.revertedWithCustomError(agreements, "NotOfficer");
      await expect(anchor(R1, C1, offReq)).to.be.revertedWithCustomError(agreements, "NotOfficer").withArgs(offReq.address);
      await expect(anchor(R1, C1, offProv, req)).to.be.revertedWithCustomError(agreements, "WrongParty");
      await expect(anchor(ethers.ZeroHash)).to.be.revertedWithCustomError(agreements, "ZeroHash");
      await expect(anchor(R1, ethers.ZeroHash)).to.be.revertedWithCustomError(agreements, "ZeroHash");
      const past = BigInt(await time.latest()) - 1n;
      await expect(agreements.connect(prov).anchorReport(ID, R1, C1, past, await approvalSig(offProv, R1, C1, past)))
        .to.be.revertedWithCustomError(agreements, "SignatureExpired");
    });

    it("K-04: no anchor at or after validUntil, no anchor on a Proposed agreement", async function () {
      await time.increaseTo(validUntil);
      await expect(anchor()).to.be.revertedWithCustomError(agreements, "AgreementNotActive");
      expect(await agreements.isActive(ID)).to.be.false;
    });

    it("no anchor on a Proposed agreement or while paused", async function () {
      const id2 = h("agreement-2");
      await propose({ agreementId: id2 });
      await expect(agreements.connect(prov).anchorReport(id2, R1, C1, FAR, await approvalSig(offProv, R1, C1, FAR, id2)))
        .to.be.revertedWithCustomError(agreements, "AgreementNotActive");
      await agreements.connect(admin).pause();
      await expect(anchor()).to.be.revertedWithCustomError(agreements, "EnforcedPause");
    });

    it("K-05: confirmed receipts count runs; maxRuns → Fulfilled", async function () {
      await anchor(R1, C1);
      await anchor(h("report-2"), h("content-2"));
      await expect(agreements.connect(prov).confirmReceipt(ID, R1)).to.be.revertedWithCustomError(agreements, "WrongParty");
      await expect(agreements.connect(req).confirmReceipt(ID, R1))
        .to.emit(agreements, "ReceiptConfirmed").withArgs(ID, R1, req.address, 1);
      await expect(agreements.connect(req).confirmReceipt(ID, R1)).to.be.revertedWithCustomError(agreements, "ReportNotAnchored");
      await expect(agreements.connect(req).confirmReceipt(ID, h("report-2")))
        .to.emit(agreements, "AgreementFulfilled").withArgs(ID, 2);
      expect((await agreements.agreements(ID)).status).to.equal(S.Fulfilled);
      expect(await agreements.isActive(ID)).to.be.false;
      await expect(anchor(h("report-3"), h("content-3"))).to.be.revertedWithCustomError(agreements, "AgreementNotActive");
    });

    it("no receipt once the agreement is no longer Active (cancelled)", async function () {
      await anchor();
      await agreements.connect(req).requestCancellation(ID, FAR, await decisionSig(offReq, 4));
      await agreements.connect(prov).requestCancellation(ID, FAR, await decisionSig(offProv, 4));
      await expect(agreements.connect(req).confirmReceipt(ID, R1))
        .to.be.revertedWithCustomError(agreements, "AgreementNotActive");
    });

    it("a report anchored in time can be confirmed after validUntil", async function () {
      await anchor();
      await time.increaseTo(validUntil + 1n);
      await expect(agreements.connect(req).confirmReceipt(ID, R1)).to.emit(agreements, "ReceiptConfirmed");
    });

    it("disputeReport needs a different hash; a disputed report cannot be confirmed", async function () {
      await anchor();
      await expect(agreements.connect(req).disputeReport(ID, R1, C1)).to.be.revertedWithCustomError(agreements, "HashMatches");
      await expect(agreements.connect(prov).disputeReport(ID, R1, h("x"))).to.be.revertedWithCustomError(agreements, "WrongParty");
      await expect(agreements.connect(req).disputeReport(ID, h("none"), h("x")))
        .to.be.revertedWithCustomError(agreements, "ReportNotAnchored");
      await expect(agreements.connect(req).disputeReport(ID, R1, h("x")))
        .to.emit(agreements, "ReportDisputed").withArgs(ID, R1, req.address, h("x"));
      expect((await agreements.anchors(ID, R1)).state).to.equal(A_.Disputed);
      await expect(agreements.connect(req).confirmReceipt(ID, R1)).to.be.revertedWithCustomError(agreements, "ReportNotAnchored");
    });

    it("records a signed manual dispute without changing a fulfilled agreement or its confirmed count", async function () {
      const report2 = h("report-2");
      const reasonHash = h("schema violation");
      const types = { ManualDispute: [
        {name: "agreementId", type: "bytes32"}, {name: "reportId", type: "bytes32"},
        {name: "reasonHash", type: "bytes32"}, {name: "deadline", type: "uint256"},
      ] };
      const message = { agreementId: ID, reportId: R1, reasonHash, deadline: FAR };
      const sig = await offReq.signTypedData(domain, types, message);
      await anchor();
      await anchor(report2);
      await expect(agreements.connect(req).manuallyDisputeReport(ID, R1, reasonHash, FAR, sig))
        .to.be.revertedWithCustomError(agreements, "ReceiptNotConfirmed");
      await agreements.connect(req).confirmReceipt(ID, R1);
      await agreements.connect(req).confirmReceipt(ID, report2);
      await expect(agreements.connect(prov).manuallyDisputeReport(ID, R1, reasonHash, FAR, sig))
        .to.be.revertedWithCustomError(agreements, "WrongParty");
      await expect(agreements.connect(req).manuallyDisputeReport(ID, R1, ethers.ZeroHash, FAR, sig))
        .to.be.revertedWithCustomError(agreements, "ZeroHash");
      await expect(agreements.connect(req).manuallyDisputeReport(ID, report2, reasonHash, FAR, sig))
        .to.be.revertedWithCustomError(agreements, "NotOfficer");
      await expect(agreements.connect(req).manuallyDisputeReport(ID, R1, reasonHash, FAR, sig))
        .to.emit(agreements, "ReportManuallyDisputed").withArgs(ID, R1, req.address, offReq.address, reasonHash);
      await expect(agreements.connect(req).manuallyDisputeReport(ID, R1, reasonHash, FAR, sig))
        .to.be.revertedWithCustomError(agreements, "ManualDisputeExists");
      expect((await agreements.agreements(ID)).status).to.equal(S.Fulfilled);
      expect((await agreements.agreements(ID)).confirmed).to.equal(2);
      expect((await agreements.anchors(ID, R1)).state).to.equal(A_.Confirmed);
    });

    it("receipts and disputes stay open while paused", async function () {
      await anchor();
      await anchor(h("report-2"), h("content-2"));
      await agreements.connect(admin).pause();
      await expect(agreements.connect(req).confirmReceipt(ID, R1)).to.emit(agreements, "ReceiptConfirmed");
      await expect(agreements.connect(req).disputeReport(ID, h("report-2"), h("x"))).to.emit(agreements, "ReportDisputed");
    });
  });

  describe("anchorAuditHead", function () {
    it("index strictly increases per node", async function () {
      await expect(agreements.connect(req).anchorAuditHead(100, h("head-100")))
        .to.emit(agreements, "AuditHeadAnchored").withArgs(req.address, 100, h("head-100"));
      expect(await agreements.lastAuditIndex(req.address)).to.equal(100n);
      expect(await agreements.lastAuditHead(req.address)).to.equal(h("head-100"));
      await expect(agreements.connect(req).anchorAuditHead(100, h("again")))
        .to.be.revertedWithCustomError(agreements, "InvalidAuditIndex");
      await expect(agreements.connect(req).anchorAuditHead(99, h("back")))
        .to.be.revertedWithCustomError(agreements, "InvalidAuditIndex");
      await agreements.connect(prov).anchorAuditHead(1, h("p-1")); // independent per node
      await expect(agreements.connect(req).anchorAuditHead(0, h("zero")))
        .to.be.revertedWithCustomError(agreements, "InvalidAuditIndex");
    });

    it("rejects a zero head and inactive nodes", async function () {
      await expect(agreements.connect(req).anchorAuditHead(1, ethers.ZeroHash))
        .to.be.revertedWithCustomError(agreements, "ZeroHash");
      await expect(agreements.connect(stranger).anchorAuditHead(1, h("x")))
        .to.be.revertedWithCustomError(agreements, "NodeInactive").withArgs(stranger.address);
    });
  });
});
