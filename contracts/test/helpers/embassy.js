// Shared fixtures + pure helpers for the Embassy* test suites.
const { ethers } = require("hardhat");

const ZERO = ethers.ZeroHash;
const h = (s) => ethers.keccak256(ethers.toUtf8Bytes(s));

/**
 * RFC 8785 (JCS) canonical JSON for the value shapes the scope hash uses: objects with
 * string keys, arrays, strings and safe integers. Keys are sorted by UTF-16 code units
 * (JS default sort) and strings are serialised exactly like JSON.stringify, which JCS
 * mandates (ECMAScript serialisation). Floats are rejected — the scope format has none.
 */
function jcs(value) {
  if (value === null || typeof value === "boolean" || typeof value === "string") {
    return JSON.stringify(value);
  }
  if (typeof value === "number") {
    if (!Number.isSafeInteger(value)) throw new Error("jcs: only safe integers supported");
    return JSON.stringify(value);
  }
  if (Array.isArray(value)) return "[" + value.map(jcs).join(",") + "]";
  const keys = Object.keys(value).sort();
  return "{" + keys.map((k) => JSON.stringify(k) + ":" + jcs(value[k])).join(",") + "}";
}

/** ADR §4: scopeHash = keccak256(JCS({"v":1,"tools":[sorted, deduplicated]})). */
function scopeCanonical(tools) {
  const sorted = [...new Set(tools)].sort();
  return jcs({ v: 1, tools: sorted });
}
function scopeHash(tools) {
  return ethers.keccak256(ethers.toUtf8Bytes(scopeCanonical(tools)));
}

/** EmbassyJobs.createJob jobId derivation (see NatSpec on createJob). */
function jobIdPreimage(chainId, contract, from, nonce) {
  return ethers.AbiCoder.defaultAbiCoder().encode(
    ["uint256", "address", "address", "uint64"],
    [chainId, contract, from, nonce]
  );
}
function computeJobId(chainId, contract, from, nonce) {
  return BigInt(ethers.keccak256(jobIdPreimage(chainId, contract, from, nonce)));
}

/** Deploys registry + jobs owned by `owner`. */
async function deployEmbassy(owner) {
  const Registry = await ethers.getContractFactory("EmbassyRegistry");
  const registry = await Registry.deploy(owner.address);
  await registry.waitForDeployment();
  const Jobs = await ethers.getContractFactory("EmbassyJobs");
  const jobs = await Jobs.deploy(await registry.getAddress(), owner.address);
  await jobs.waitForDeployment();
  return { registry, jobs };
}

// ── EIP-712 (ADR-K01/K02) ─────────────────────────────────────────────────

const REGISTRY_TYPES = {
  RegisterNode: [
    { name: "node", type: "address" }, { name: "owner", type: "address" },
    { name: "encPubKey", type: "bytes32" }, { name: "nonce", type: "uint256" },
    { name: "deadline", type: "uint256" },
  ],
  SetOfficer: [
    { name: "node", type: "address" }, { name: "officer", type: "address" },
    { name: "active", type: "bool" }, { name: "nonce", type: "uint256" },
    { name: "deadline", type: "uint256" },
  ],
  FreezeNode: [
    { name: "node", type: "address" }, { name: "nonce", type: "uint256" },
    { name: "deadline", type: "uint256" },
  ],
};

const AGREEMENT_TYPES = {
  ProposeAgreement: [
    { name: "agreementId", type: "bytes32" }, { name: "requester", type: "address" },
    { name: "provider", type: "address" }, { name: "templateHash", type: "bytes32" },
    { name: "termsHash", type: "bytes32" }, { name: "validUntil", type: "uint64" },
    { name: "maxRuns", type: "uint32" }, { name: "deadline", type: "uint256" },
  ],
  AgreementDecision: [
    { name: "agreementId", type: "bytes32" }, { name: "termsHash", type: "bytes32" },
    { name: "decision", type: "uint8" }, { name: "deadline", type: "uint256" },
  ],
  ReportApproval: [
    { name: "agreementId", type: "bytes32" }, { name: "reportId", type: "bytes32" },
    { name: "contentHash", type: "bytes32" }, { name: "deadline", type: "uint256" },
  ],
};

/** Far-future deadline for tests that do not exercise expiry. */
const FAR = 2n ** 63n;

async function domainOf(contract, name, version) {
  const { chainId } = await contract.runner.provider.getNetwork();
  return { name, version, chainId, verifyingContract: await contract.getAddress() };
}
const registryDomain = (registry) => domainOf(registry, "EmbassyRegistry", "2");
const agreementsDomain = (agreements) => domainOf(agreements, "EmbassyAgreements", "1");

/**
 * Deterministic owner wallet per node: owners only sign (ADR-K01), so they need no
 * funds, and a node keeps the same owner across deregister/register.
 */
function ownerFor(node) {
  return new ethers.Wallet(ethers.keccak256(ethers.toUtf8Bytes(`owner:${node.address.toLowerCase()}`)));
}

async function signRegister(registry, owner, node, encPubKey, deadline = FAR, nonce) {
  if (nonce === undefined) nonce = await registry.ownerNonce(node.address);
  return owner.signTypedData(await registryDomain(registry), { RegisterNode: REGISTRY_TYPES.RegisterNode },
    { node: node.address, owner: owner.address, encPubKey, nonce, deadline });
}

async function signSetOfficer(registry, owner, node, officer, active, deadline = FAR, nonce) {
  if (nonce === undefined) nonce = await registry.ownerNonce(node.address);
  return owner.signTypedData(await registryDomain(registry), { SetOfficer: REGISTRY_TYPES.SetOfficer },
    { node: node.address, officer, active, nonce, deadline });
}

async function signFreeze(registry, owner, nodeAddr, deadline = FAR, nonce) {
  if (nonce === undefined) nonce = await registry.ownerNonce(nodeAddr);
  return owner.signTypedData(await registryDomain(registry), { FreezeNode: REGISTRY_TYPES.FreezeNode },
    { node: nodeAddr, nonce, deadline });
}

/**
 * register() as `signer` with its deterministic owner's signature. Returns the tx
 * promise so callers can `expect(...).to.be.revertedWith...`.
 */
async function registerAs(registry, signer, encPubKey, blobEndpoint, displayName, owner = ownerFor(signer)) {
  const sig = await signRegister(registry, owner, signer, encPubKey);
  return registry.connect(signer).register(encPubKey, blobEndpoint, displayName, owner.address, FAR, sig);
}

async function registerNode(registry, signer, tag) {
  await registerAs(registry, signer, h(`key-${tag}`), `https://${tag}.example/blobs`, `Node ${tag}`);
}

/** Owner of `node` authorises `officer` (an address). */
async function addOfficer(registry, node, officer, active = true) {
  const sig = await signSetOfficer(registry, ownerFor(node), node, officer, active);
  return registry.connect(node).setOfficer(officer, active, FAR, sig);
}

/** Active link a → b with the given scope hash. */
async function activateLink(jobs, a, b, scope) {
  await jobs.connect(a).proposeLink(b.address, scope);
  await jobs.connect(b).acceptLink(a.address, scope);
}

module.exports = {
  ZERO, h, jcs, scopeCanonical, scopeHash, jobIdPreimage, computeJobId,
  deployEmbassy, registerNode, activateLink,
  REGISTRY_TYPES, AGREEMENT_TYPES, FAR, registryDomain, agreementsDomain, ownerFor,
  signRegister, signSetOfficer, signFreeze, registerAs, addOfficer,
};
