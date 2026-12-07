// EIP-712 cross-language vectors (ADR-K02 §2.5): contracts/test/vectors/eip712.json is
// produced here with ethers v6 and read by Go (services/shared/pkg/eip712) and Dart.
// Regenerate with: UPDATE_VECTORS=1 npx hardhat test test/EIP712Vectors.test.js
const { expect } = require("chai");
const { ethers } = require("hardhat");
const fs = require("fs");
const path = require("path");
const { REGISTRY_TYPES, AGREEMENT_TYPES, h } = require("./helpers/embassy");

const FILE = path.join(__dirname, "vectors", "eip712.json");

// Fixed, test-only keys and addresses — never use them on a real network.
const KEYS = {
  owner: ethers.keccak256(ethers.toUtf8Bytes("agent-tale/eip712-vectors/owner")),
  officer: ethers.keccak256(ethers.toUtf8Bytes("agent-tale/eip712-vectors/officer")),
  node: ethers.keccak256(ethers.toUtf8Bytes("agent-tale/eip712-vectors/node")),
};
const CHAIN_ID = 10143;
const REGISTRY = "0x1111111111111111111111111111111111111111";
const AGREEMENTS = "0x2222222222222222222222222222222222222222";
const JOBS = "0x3333333333333333333333333333333333333333";
const PEER = "0x00000000000000000000000000000000000000bb";

// Off-chain only (F-DLV-02): the Officer's reject / reject_rerun decision is
// verified by the node, not by a contract, but uses the agreements domain.
const DECISION_TYPES = {
  ReportDecision: [
    { name: "agreementId", type: "bytes32" }, { name: "reportId", type: "bytes32" },
    { name: "contentHash", type: "bytes32" }, { name: "decision", type: "uint8" },
    { name: "reasonHash", type: "bytes32" }, { name: "deadline", type: "uint256" },
  ],
};

const BLOB_TYPES = {
  BlobFetch: [
    { name: "jobId", type: "uint256" }, { name: "blobId", type: "bytes32" },
    { name: "kind", type: "uint8" }, { name: "ts", type: "uint64" },
  ],
  // Off-chain (F-GW-03b): the recipient Officer's approve/reject of an inbound
  // job, verified by the node in the jobs domain.
  JobDecision: [
    { name: "recipient", type: "address" }, { name: "jobId", type: "uint256" },
    { name: "approve", type: "bool" }, { name: "reasonCode", type: "uint8" },
    { name: "reasonHash", type: "bytes32" }, { name: "deadline", type: "uint256" },
  ],
};

// EmbassyAgreements.manuallyDisputeReport (requester Officer).
const MANUAL_DISPUTE_TYPES = {
  ManualDispute: [
    { name: "agreementId", type: "bytes32" }, { name: "reportId", type: "bytes32" },
    { name: "reasonHash", type: "bytes32" }, { name: "deadline", type: "uint256" },
  ],
};

function vector(name, domain, types, primaryType, message, key) {
  const wallet = new ethers.Wallet(key);
  const one = { [primaryType]: types[primaryType] };
  const enc = ethers.TypedDataEncoder.from(one);
  const digest = ethers.TypedDataEncoder.hash(domain, one, message);
  return {
    name,
    domain,
    primaryType,
    types: one,
    message,
    encodeType: enc.encodeType(primaryType),
    typeHash: ethers.keccak256(ethers.toUtf8Bytes(enc.encodeType(primaryType))),
    domainSeparator: ethers.TypedDataEncoder.hashDomain(domain),
    structHash: ethers.TypedDataEncoder.hashStruct(primaryType, one, message),
    digest,
    signer: wallet.address,
    signature: wallet.signingKey.sign(digest).serialized,
  };
}

// Message values are JSON-safe: big integers as decimal strings, bytes as 0x-hex.
function build() {
  const node = new ethers.Wallet(KEYS.node).address;
  const owner = new ethers.Wallet(KEYS.owner).address;
  const officer = new ethers.Wallet(KEYS.officer).address;
  const R = { name: "EmbassyRegistry", version: "2", chainId: CHAIN_ID, verifyingContract: REGISTRY };
  const A = { name: "EmbassyAgreements", version: "1", chainId: CHAIN_ID, verifyingContract: AGREEMENTS };
  const B = { name: "AgentTaleEmbassy", version: "1", chainId: CHAIN_ID, verifyingContract: JOBS };
  const deadline = "1798761600"; // 2027-01-01T00:00:00Z
  const agreementId = h("agreement/vector-1");
  const terms = h("terms/vector-1");
  const v = [
    vector("register_node", R, REGISTRY_TYPES, "RegisterNode",
      { node, owner, encPubKey: h("x25519/vector"), nonce: "0", deadline }, KEYS.owner),
    vector("set_officer_add", R, REGISTRY_TYPES, "SetOfficer",
      { node, officer, active: true, nonce: "1", deadline }, KEYS.owner),
    vector("set_officer_remove", R, REGISTRY_TYPES, "SetOfficer",
      { node, officer, active: false, nonce: "2", deadline }, KEYS.owner),
    vector("freeze_node", R, REGISTRY_TYPES, "FreezeNode",
      { node, nonce: "3", deadline }, KEYS.owner),
    vector("propose_agreement", A, AGREEMENT_TYPES, "ProposeAgreement",
      { agreementId, requester: node, provider: PEER, templateHash: h("template/vector-1"),
        termsHash: terms, validUntil: "1801353600", maxRuns: 30, deadline }, KEYS.officer),
  ];
  for (const [decision, label] of [[1, "accept"], [2, "reject"], [3, "cancel"], [4, "request_cancellation"]]) {
    v.push(vector(`agreement_decision_${label}`, A, AGREEMENT_TYPES, "AgreementDecision",
      { agreementId, termsHash: terms, decision, deadline }, KEYS.officer));
  }
  v.push(vector("report_approval", A, AGREEMENT_TYPES, "ReportApproval",
    { agreementId, reportId: h("report/vector-1"), contentHash: h("content/vector-1"), deadline }, KEYS.officer));
  for (const [label, decision] of [["reject", 2], ["reject_rerun", 3]]) {
    v.push(vector("report_decision_" + label, A, DECISION_TYPES, "ReportDecision",
      { agreementId, reportId: h("report/vector-1"), contentHash: h("content/vector-1"), decision,
        reasonHash: h("reason/vector-1"), deadline }, KEYS.officer));
  }
  v.push(vector("blob_fetch", B, BLOB_TYPES, "BlobFetch",
    { jobId: "115792089237316195423570985008687907853269984665640564039457584007913129639935",
      blobId: h("blob/vector-1"), kind: 1, ts: "1798761600" }, KEYS.node));
  v.push(vector("manual_dispute", A, MANUAL_DISPUTE_TYPES, "ManualDispute",
    { agreementId, reportId: h("report/vector-1"), reasonHash: h("reason/vector-1"), deadline }, KEYS.officer));
  for (const [label, approve, reasonCode] of [["approve", true, 0], ["reject", false, 5]]) {
    v.push(vector("job_decision_" + label, B, BLOB_TYPES, "JobDecision",
      { recipient: node, jobId: "42", approve, reasonCode,
        reasonHash: ethers.keccak256(ethers.toUtf8Bytes(approve ? "" : "out of scope")), deadline }, KEYS.officer));
  }
  return {
    _comment:
      "Generated by contracts/test/EIP712Vectors.test.js (UPDATE_VECTORS=1). ethers v6 TypedDataEncoder; " +
      "signatures are r||s||v (v=27/28), deterministic (RFC 6979). Keys are public test keys — never fund them.",
    keys: KEYS,
    vectors: v,
  };
}

describe("EIP-712 vectors (contracts/test/vectors/eip712.json)", function () {
  it("the committed file matches what ethers produces", function () {
    const vectors = build();
    if (process.env.UPDATE_VECTORS) {
      fs.mkdirSync(path.dirname(FILE), { recursive: true });
      fs.writeFileSync(FILE, JSON.stringify(vectors, null, 2) + "\n");
    }
    expect(JSON.parse(fs.readFileSync(FILE, "utf8"))).to.deep.equal(vectors);
  });

  it("every signature recovers to its signer", function () {
    for (const t of build().vectors) {
      expect(ethers.recoverAddress(t.digest, t.signature), t.name).to.equal(t.signer);
    }
  });

  it("the contracts hash the same struct for the same message", async function () {
    const [admin] = await ethers.getSigners();
    const registry = await (await ethers.getContractFactory("EmbassyRegistry")).deploy(admin.address);
    const agreements = await (await ethers.getContractFactory("EmbassyAgreements"))
      .deploy(await registry.getAddress(), admin.address);
    const byName = Object.fromEntries(build().vectors.map((t) => [t.name, t]));
    expect(await registry.REGISTER_NODE_TYPEHASH()).to.equal(byName.register_node.typeHash);
    expect(await registry.SET_OFFICER_TYPEHASH()).to.equal(byName.set_officer_add.typeHash);
    expect(await registry.FREEZE_NODE_TYPEHASH()).to.equal(byName.freeze_node.typeHash);
    expect(await agreements.PROPOSE_AGREEMENT_TYPEHASH()).to.equal(byName.propose_agreement.typeHash);
    expect(await agreements.AGREEMENT_DECISION_TYPEHASH()).to.equal(byName.agreement_decision_accept.typeHash);
    expect(await agreements.REPORT_APPROVAL_TYPEHASH()).to.equal(byName.report_approval.typeHash);
    expect(await agreements.MANUAL_DISPUTE_TYPEHASH()).to.equal(byName.manual_dispute.typeHash);
  });
});
