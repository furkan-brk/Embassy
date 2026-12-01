"use strict";

const fs = require("fs");
const path = require("path");
const { execFileSync, spawn } = require("child_process");

const REPO_ROOT = path.resolve(__dirname, "../../../../..");
const CONTRACTS_DIR = path.join(REPO_ROOT, "contracts");
const E2E_DIR = path.resolve(__dirname, "../..");

const ethers = require(path.join(CONTRACTS_DIR, "node_modules/ethers"));

const HARDHAT_MNEMONIC = "test test test test test test test test test test test junk";
const FAR = 2n ** 63n;
const ZERO = ethers.ZeroHash;

const h = (s) => ethers.keccak256(ethers.toUtf8Bytes(s));

function hardhatWallet(index, provider) {
  const pathStr = `m/44'/60'/0'/0/${index}`;
  const hd = ethers.HDNodeWallet.fromMnemonic(
    ethers.Mnemonic.fromPhrase(HARDHAT_MNEMONIC),
    pathStr
  );
  return provider ? hd.connect(provider) : hd;
}

function loadArtifact(contractName) {
  const file = path.join(
    CONTRACTS_DIR,
    "artifacts/contracts",
    `${contractName}.sol`,
    `${contractName}.json`
  );
  if (!fs.existsSync(file)) {
    throw new Error(`Missing compiled artifact: ${file}. Run \`npx hardhat compile\` in contracts/ first.`);
  }
  return JSON.parse(fs.readFileSync(file, "utf8"));
}

function getProvider() {
  const url = process.env.E2E_RPC_URL || process.env.EMBASSY_HARDHAT_RPC || "http://127.0.0.1:18545";
  return new ethers.JsonRpcProvider(url, undefined, { cacheTimeout: -1, batchMaxCount: 1 });
}

async function ensureRpcReady(provider) {
  const net = await provider.getNetwork();
  if (Number(net.chainId) !== 31337) {
    throw new Error(`Expected local Hardhat chainId 31337, got ${net.chainId}`);
  }
}

async function deployContract(deployer, contractName, ...args) {
  const art = loadArtifact(contractName);
  const factory = new ethers.ContractFactory(art.abi, art.bytecode, deployer);
  const contract = await factory.deploy(...args);
  await contract.waitForDeployment();
  return contract;
}

async function deployFreshEmbassyStack(deployer) {
  const registry = await deployContract(deployer, "EmbassyRegistry", deployer.address);
  const regAddr = await registry.getAddress();
  const jobs = await deployContract(deployer, "EmbassyJobs", regAddr, deployer.address);
  const agreements = await deployContract(deployer, "EmbassyAgreements", regAddr, deployer.address);
  return { registry, jobs, agreements };
}

function ownerFor(nodeAddr) {
  return new ethers.Wallet(ethers.keccak256(ethers.toUtf8Bytes(`e2e-owner:${nodeAddr.toLowerCase()}`)));
}

function officerFor(nodeAddr, tag = "1") {
  return new ethers.Wallet(ethers.keccak256(ethers.toUtf8Bytes(`e2e-officer:${tag}:${nodeAddr.toLowerCase()}`)));
}

const REGISTRY_TYPES = {
  RegisterNode: [
    { name: "node", type: "address" },
    { name: "owner", type: "address" },
    { name: "encPubKey", type: "bytes32" },
    { name: "nonce", type: "uint256" },
    { name: "deadline", type: "uint256" },
  ],
  SetOfficer: [
    { name: "node", type: "address" },
    { name: "officer", type: "address" },
    { name: "active", type: "bool" },
    { name: "nonce", type: "uint256" },
    { name: "deadline", type: "uint256" },
  ],
  FreezeNode: [
    { name: "node", type: "address" },
    { name: "nonce", type: "uint256" },
    { name: "deadline", type: "uint256" },
  ],
};

const AGREEMENT_TYPES = {
  ProposeAgreement: [
    { name: "agreementId", type: "bytes32" },
    { name: "requester", type: "address" },
    { name: "provider", type: "address" },
    { name: "templateHash", type: "bytes32" },
    { name: "termsHash", type: "bytes32" },
    { name: "validUntil", type: "uint64" },
    { name: "maxRuns", type: "uint32" },
    { name: "deadline", type: "uint256" },
  ],
  AgreementDecision: [
    { name: "agreementId", type: "bytes32" },
    { name: "termsHash", type: "bytes32" },
    { name: "decision", type: "uint8" },
    { name: "deadline", type: "uint256" },
  ],
  ReportApproval: [
    { name: "agreementId", type: "bytes32" },
    { name: "reportId", type: "bytes32" },
    { name: "contentHash", type: "bytes32" },
    { name: "deadline", type: "uint256" },
  ],
};

async function registryDomain(registry) {
  const { chainId } = await registry.runner.provider.getNetwork();
  return {
    name: "EmbassyRegistry",
    version: "2",
    chainId,
    verifyingContract: await registry.getAddress(),
  };
}

async function agreementsDomain(agreements) {
  const { chainId } = await agreements.runner.provider.getNetwork();
  return {
    name: "EmbassyAgreements",
    version: "1",
    chainId,
    verifyingContract: await agreements.getAddress(),
  };
}

async function signRegister(registry, owner, nodeAddr, encPubKey, deadline = FAR, nonceOverride) {
  const nonce = nonceOverride !== undefined ? nonceOverride : await registry.ownerNonce(nodeAddr);
  return owner.signTypedData(
    await registryDomain(registry),
    { RegisterNode: REGISTRY_TYPES.RegisterNode },
    { node: nodeAddr, owner: owner.address, encPubKey, nonce, deadline }
  );
}

async function signSetOfficer(registry, owner, nodeAddr, officerAddr, active, deadline = FAR, nonceOverride) {
  const nonce = nonceOverride !== undefined ? nonceOverride : await registry.ownerNonce(nodeAddr);
  return owner.signTypedData(
    await registryDomain(registry),
    { SetOfficer: REGISTRY_TYPES.SetOfficer },
    { node: nodeAddr, officer: officerAddr, active, nonce, deadline }
  );
}

async function signFreeze(registry, owner, nodeAddr, deadline = FAR, nonceOverride) {
  const nonce = nonceOverride !== undefined ? nonceOverride : await registry.ownerNonce(nodeAddr);
  return owner.signTypedData(
    await registryDomain(registry),
    { FreezeNode: REGISTRY_TYPES.FreezeNode },
    { node: nodeAddr, nonce, deadline }
  );
}

async function registerNode(registry, signer, tag, owner = ownerFor(signer.address)) {
  const encPubKey = h(`enc:${tag}:${signer.address}`);
  const sig = await signRegister(registry, owner, signer.address, encPubKey);
  const tx = await registry
    .connect(signer)
    .register(encPubKey, `https://${tag}.example.invalid/blobs`, `Node ${tag}`, owner.address, FAR, sig);
  await tx.wait();
  return { owner, encPubKey };
}

async function addOfficer(registry, nodeSigner, owner, officerAddr, active = true) {
  const sig = await signSetOfficer(registry, owner, nodeSigner.address, officerAddr, active);
  const tx = await registry.connect(nodeSigner).setOfficer(officerAddr, active, FAR, sig);
  return tx.wait();
}

function jcs(value) {
  if (value === null || typeof value === "boolean" || typeof value === "string") {
    return JSON.stringify(value);
  }
  if (typeof value === "number") {
    return JSON.stringify(value);
  }
  if (Array.isArray(value)) return "[" + value.map(jcs).join(",") + "]";
  const keys = Object.keys(value).sort();
  return "{" + keys.map((k) => JSON.stringify(k) + ":" + jcs(value[k])).join(",") + "}";
}

function scopeHash(tools) {
  const sorted = [...new Set(tools)].sort();
  return ethers.keccak256(ethers.toUtf8Bytes(jcs({ v: 1, tools: sorted })));
}

async function expectCustomError(promiseOrFn, contract, errorName, checkArgs) {
  const p = typeof promiseOrFn === "function" ? promiseOrFn() : promiseOrFn;
  let err;
  try {
    const tx = await p;
    if (tx && typeof tx.wait === "function") {
      await tx.wait();
    }
  } catch (e) {
    err = e;
  }
  if (!err) {
    throw new Error(`Expected revert with custom error ${errorName}, but call succeeded`);
  }
  const data =
    err.data ||
    err?.info?.error?.data ||
    err?.info?.error?.data?.data ||
    err?.error?.data;
  if (data && contract?.interface) {
    let parsed;
    try {
      parsed = contract.interface.parseError(data);
    } catch (_) {
      parsed = null;
    }
    if (parsed) {
      if (parsed.name !== errorName) {
        throw new Error(`Expected custom error ${errorName}, got ${parsed.name}(${parsed.args.join(", ")})`);
      }
      if (checkArgs) checkArgs(parsed.args);
      return parsed;
    }
  }
  const msg = String(err.shortMessage || err.message || err);
  if (msg.includes(errorName)) {
    return { name: errorName, args: [] };
  }
  throw new Error(`Expected custom error ${errorName}, got error: ${msg}`);
}

async function fundFreshWallet(funder, provider, ethAmount = "2.0") {
  const w = ethers.Wallet.createRandom().connect(provider);
  const tx = await funder.sendTransaction({
    to: w.address,
    value: ethers.parseEther(ethAmount),
  });
  await tx.wait();
  return w;
}

async function latestTimestamp(provider) {
  const blk = await provider.getBlock("latest");
  return BigInt(blk.timestamp);
}

async function advanceTimeTo(provider, targetTs) {
  await provider.send("evm_setNextBlockTimestamp", [Number(targetTs)]);
  await provider.send("evm_mine", []);
}

async function advanceTimeBy(provider, deltaSeconds) {
  const cur = await latestTimestamp(provider);
  await advanceTimeTo(provider, cur + BigInt(deltaSeconds));
}

function makeHighSSignature(sigHex) {
  const sig = ethers.Signature.from(sigHex);
  const secp256k1N = 0xfffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141n;
  const highS = secp256k1N - BigInt(sig.s);
  const flippedV = sig.v === 27 ? 28 : 27;
  return ethers.concat([sig.r, ethers.toBeHex(highS, 32), new Uint8Array([flippedV])]);
}

module.exports = {
  REPO_ROOT,
  CONTRACTS_DIR,
  E2E_DIR,
  ethers,
  FAR,
  ZERO,
  h,
  hardhatWallet,
  loadArtifact,
  getProvider,
  ensureRpcReady,
  deployContract,
  deployFreshEmbassyStack,
  ownerFor,
  officerFor,
  REGISTRY_TYPES,
  AGREEMENT_TYPES,
  registryDomain,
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
  execFileSync,
  spawn,
};
