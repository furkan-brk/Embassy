// Deploys ONLY the federation contracts (ADR docs/rfc/zincir-federasyonu.md §3):
// EmbassyRegistry, then EmbassyJobs(registry). The deployer becomes owner of both.
// The three legacy contracts are not touched — use scripts/deploy.js for those.
//
// deployments.json (the monad_testnet file scripts/deploy.js writes) is merged, not
// overwritten: existing addresses are kept and contracts.EmbassyRegistry /
// contracts.EmbassyJobs are added or replaced. Every other network writes
// deployments.<network>.json, so a local run never pollutes the testnet file. If
// deployments.json turns out to describe another chain, the script refuses to merge.
//
// Usage:
//   npm run deploy:embassy         # monad_testnet (DEPLOYER_PRIVATE_KEY in .env)
//   npm run deploy:embassy:local   # localhost (`npm run node` in another terminal)
const hre = require("hardhat");
const fs = require("fs");
const path = require("path");

const { ethers, network } = hre;

function outputFile(chainId) {
  const name = network.name === "monad_testnet" ? "deployments.json" : `deployments.${network.name}.json`;
  const file = path.join(__dirname, "..", name);
  if (!fs.existsSync(file)) return { file, existing: null };
  const existing = JSON.parse(fs.readFileSync(file, "utf8"));
  if (existing.chainId !== undefined && Number(existing.chainId) !== chainId) {
    throw new Error(`${name} describes chainId ${existing.chainId}, not ${chainId}; refusing to merge`);
  }
  return { file, existing };
}

async function main() {
  const chainId = Number((await ethers.provider.getNetwork()).chainId);
  console.log(`\n=== Agent Tale — Embassy contracts → ${network.name} (chainId ${chainId}) ===\n`);
  const { file, existing } = outputFile(chainId); // fail before spending gas
  const [deployer] = await ethers.getSigners();
  console.log("Deployer :", deployer.address);
  const bal = await ethers.provider.getBalance(deployer.address);
  console.log("Balance  :", ethers.formatEther(bal), "MON\n");
  if (bal === 0n) throw new Error("deployer has no balance");

  // ── EmbassyRegistry ─────────────────────────────────────────────────────
  console.log("Deploying EmbassyRegistry...");
  const Registry = await ethers.getContractFactory("EmbassyRegistry");
  const registry = await Registry.deploy(deployer.address);
  await registry.waitForDeployment();
  const registryAddr = await registry.getAddress();
  console.log("  ✓ EmbassyRegistry:", registryAddr);

  // ── EmbassyJobs ─────────────────────────────────────────────────────────
  console.log("Deploying EmbassyJobs...");
  const Jobs = await ethers.getContractFactory("EmbassyJobs");
  const jobs = await Jobs.deploy(registryAddr, deployer.address);
  await jobs.waitForDeployment();
  const jobsAddr = await jobs.getAddress();
  console.log("  ✓ EmbassyJobs    :", jobsAddr);

  if ((await jobs.registry()) !== registryAddr) throw new Error("EmbassyJobs.registry() mismatch");

  // ── Save deployment (merge) ─────────────────────────────────────────────
  const out = existing || { network: network.name, chainId, contracts: {} };
  out.network = network.name;
  out.chainId = chainId;
  out.contracts = { ...(out.contracts || {}), EmbassyRegistry: registryAddr, EmbassyJobs: jobsAddr };
  out.embassy = {
    deployer: deployer.address,
    deployedAt: new Date().toISOString(),
    registryBlock: (await registry.deploymentTransaction().wait()).blockNumber,
    jobsBlock: (await jobs.deploymentTransaction().wait()).blockNumber,
  };
  fs.writeFileSync(file, JSON.stringify(out, null, 2) + "\n");
  console.log(`\nSaved to ${path.basename(file)}`);

  console.log("\n--- Add to backend .env ---");
  console.log(`EMBASSY_REGISTRY_ADDRESS=${registryAddr}`);
  console.log(`EMBASSY_JOBS_ADDRESS=${jobsAddr}`);
  console.log("---------------------------");
  console.log(`Listener start blocks: registry ${out.embassy.registryBlock}, jobs ${out.embassy.jobsBlock}\n`);
}

main().catch((e) => { console.error(e); process.exit(1); });
