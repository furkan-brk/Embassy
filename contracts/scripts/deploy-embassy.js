// Deploys the federation contracts (ADR-K01/K02, F-CHN-06):
//   EmbassyRegistry v2 → EmbassyJobs(registry) → EmbassyAgreements(registry)
// The deployer becomes the (pause-only) contract owner of all three. The legacy
// contracts are not touched — use scripts/deploy.js for those.
//
// Output (NFR-K3):
//   deployments/<network>.json — addresses, deploy blocks and tx hashes of THIS deploy,
//     plus `history`: every earlier embassy deploy recorded in that file (a redeploy is a
//     new address; the old one is archived, never lost). Only monad_testnet.json is
//     committed; hardhat/localhost files are git-ignored.
//   deployments.json (monad_testnet) / deployments.<network>.json — the legacy merged
//     file other scripts and docs read; contracts.Embassy* are added or replaced.
// A file that describes another chainId is refused before any gas is spent.
//
// Optional: VERIFY=1 runs `hardhat verify` for each contract (needs an explorer /
// Sourcify config for the network; failures are reported, not fatal).
//
// Usage:
//   npm run deploy:embassy         # monad_testnet (DEPLOYER_PRIVATE_KEY in contracts/.env)
//   npm run deploy:embassy:local   # localhost (`npm run node` in another terminal)
const hre = require("hardhat");
const fs = require("fs");
const path = require("path");

const { ethers, network } = hre;
const ROOT = path.join(__dirname, "..");

function readChecked(file, chainId) {
  if (!fs.existsSync(file)) return null;
  const existing = JSON.parse(fs.readFileSync(file, "utf8"));
  if (existing.chainId !== undefined && Number(existing.chainId) !== chainId) {
    throw new Error(`${path.relative(ROOT, file)} describes chainId ${existing.chainId}, not ${chainId}; refusing to merge`);
  }
  return existing;
}

function legacyFile() {
  const name = network.name === "monad_testnet" ? "deployments.json" : `deployments.${network.name}.json`;
  return path.join(ROOT, name);
}

async function deploy(name, ...args) {
  process.stdout.write(`Deploying ${name.padEnd(17)} `);
  const F = await ethers.getContractFactory(name);
  const c = await F.deploy(...args);
  await c.waitForDeployment();
  const r = await c.deploymentTransaction().wait();
  const address = await c.getAddress();
  console.log(`✓ ${address} (block ${r.blockNumber}, gas ${r.gasUsed})`);
  return { contract: c, address, block: r.blockNumber, tx: r.hash, args };
}

async function main() {
  const chainId = Number((await ethers.provider.getNetwork()).chainId);
  console.log(`\n=== Agent Tale — Embassy contracts → ${network.name} (chainId ${chainId}) ===\n`);
  const outFile = path.join(ROOT, "deployments", `${network.name}.json`);
  const previous = readChecked(outFile, chainId); // fail before spending gas
  const legacy = readChecked(legacyFile(), chainId);

  const [deployer] = await ethers.getSigners();
  const bal = await ethers.provider.getBalance(deployer.address);
  console.log("Deployer :", deployer.address);
  console.log("Balance  :", ethers.formatEther(bal), "MON\n");
  if (bal === 0n) throw new Error("deployer has no balance");

  const registry = await deploy("EmbassyRegistry", deployer.address);
  const jobs = await deploy("EmbassyJobs", registry.address, deployer.address);
  const agreements = await deploy("EmbassyAgreements", registry.address, deployer.address);

  // Post-deploy checks: wiring and EIP-712 domains.
  if ((await jobs.contract.registry()) !== registry.address) throw new Error("EmbassyJobs.registry() mismatch");
  if ((await agreements.contract.registry()) !== registry.address) throw new Error("EmbassyAgreements.registry() mismatch");
  const [, rName, rVersion] = await registry.contract.eip712Domain();
  const [, aName, aVersion] = await agreements.contract.eip712Domain();
  if (`${rName}/${rVersion}` !== "EmbassyRegistry/2") throw new Error(`registry domain ${rName}/${rVersion}`);
  if (`${aName}/${aVersion}` !== "EmbassyAgreements/1") throw new Error(`agreements domain ${aName}/${aVersion}`);

  const entry = (d) => ({ address: d.address, block: d.block, tx: d.tx });
  const archived = previous ? { ...previous } : null;
  if (archived) delete archived.history;
  const out = {
    network: network.name,
    chainId,
    deployer: deployer.address,
    deployedAt: new Date().toISOString(),
    contracts: {
      EmbassyRegistry: entry(registry),
      EmbassyJobs: entry(jobs),
      EmbassyAgreements: entry(agreements),
    },
    history: archived ? [...(previous.history || []), archived] : [],
  };
  fs.mkdirSync(path.dirname(outFile), { recursive: true });
  fs.writeFileSync(outFile, JSON.stringify(out, null, 2) + "\n");
  console.log(`\nSaved ${path.relative(ROOT, outFile)}`);

  const merged = legacy || { network: network.name, chainId, contracts: {} };
  merged.network = network.name;
  merged.chainId = chainId;
  merged.contracts = {
    ...(merged.contracts || {}),
    EmbassyRegistry: registry.address,
    EmbassyJobs: jobs.address,
    EmbassyAgreements: agreements.address,
  };
  merged.embassy = {
    deployer: deployer.address,
    deployedAt: out.deployedAt,
    registryBlock: registry.block,
    jobsBlock: jobs.block,
    agreementsBlock: agreements.block,
  };
  fs.writeFileSync(legacyFile(), JSON.stringify(merged, null, 2) + "\n");
  console.log(`Merged into ${path.basename(legacyFile())}`);

  if (process.env.VERIFY === "1") {
    for (const d of [registry, jobs, agreements]) {
      try {
        await hre.run("verify:verify", { address: d.address, constructorArguments: d.args });
        console.log(`  ✓ verified ${d.address}`);
      } catch (e) {
        console.log(`  ✗ verify ${d.address}: ${e.message.split("\n")[0]}`);
      }
    }
  }

  const startBlock = Math.min(registry.block, jobs.block, agreements.block);
  console.log("\n--- Backend env (dev/embassy) ---");
  console.log(`EMBASSY_REGISTRY_ADDRESS=${registry.address}`);
  console.log(`EMBASSY_JOBS_ADDRESS=${jobs.address}`);
  console.log(`EMBASSY_AGREEMENTS_ADDRESS=${agreements.address}`);
  console.log(`EMBASSY_LISTENER_START_BLOCK=${startBlock}`);
  console.log("---------------------------------");
  console.log("Registry v2 is a NEW deployment: every node registers again with its owner signature (ADR-K01 §3).\n");
}

main().catch((e) => { console.error(e); process.exit(1); });
