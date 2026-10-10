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

async function registerNode(registry, signer, tag) {
  await registry.connect(signer).register(h(`key-${tag}`), `https://${tag}.example/blobs`, `Node ${tag}`);
}

/** Active link a → b with the given scope hash. */
async function activateLink(jobs, a, b, scope) {
  await jobs.connect(a).proposeLink(b.address, scope);
  await jobs.connect(b).acceptLink(a.address, scope);
}

module.exports = {
  ZERO, h, jcs, scopeCanonical, scopeHash, jobIdPreimage, computeJobId,
  deployEmbassy, registerNode, activateLink,
};
