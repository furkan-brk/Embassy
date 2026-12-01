// One-shot deploy step of the compose "chain" profile (F-CHN-08, R2 plan B).
//
// A fresh `hardhat node` deploys the three Embassy contracts from account #0
// at nonces 0, 1, 2, so the addresses are fixed. The nodes are configured with
// exactly these (dev/embassy/example.env); this step deploys only when the
// registry address has no code yet and fails loudly if a deploy lands
// elsewhere (the chain was used before the deploy).
//
//   HARDHAT_RPC_URL=http://hardhat:8545 npx hardhat run scripts/deploy-embassy-local.js --network localhost
//
// EMBASSY_DEPLOYMENTS_DIR (compose: /deployments, a volume shared read-only
// with the nodes) receives embassy-chain.json + embassy-chain.env with the
// addresses, chain id and start block; nodes read it via EMBASSY_CONTRACTS_FILE.
//
// The hardhat node keeps its state in memory: restarting the container starts
// a new chain, so the nodes' listener checkpoints and registrations must be
// reset too (docker compose down -v for the demo).
const fs = require("fs");
const path = require("path");
const { ethers, network } = require("hardhat");

function publish(chainId, startBlock) {
  const dir = process.env.EMBASSY_DEPLOYMENTS_DIR;
  if (!dir) return;
  fs.mkdirSync(dir, { recursive: true });
  const art = { network: network.name, chainId, startBlock, contracts: EXPECTED, writtenAt: new Date().toISOString() };
  const env = [
    `EMBASSY_REGISTRY_ADDRESS=${EXPECTED.EmbassyRegistry}`,
    `EMBASSY_JOBS_ADDRESS=${EXPECTED.EmbassyJobs}`,
    `EMBASSY_AGREEMENTS_ADDRESS=${EXPECTED.EmbassyAgreements}`,
    `EMBASSY_LISTENER_START_BLOCK=${startBlock}`,
    `MONAD_CHAIN_ID=${chainId}`,
  ].join("\n") + "\n";
  // write-then-rename so a node never reads a half-written file
  for (const [name, body] of [["embassy-chain.env", env], ["embassy-chain.json", JSON.stringify(art, null, 2) + "\n"]]) {
    const tmp = path.join(dir, `.${name}.tmp`);
    fs.writeFileSync(tmp, body);
    fs.renameSync(tmp, path.join(dir, name));
  }
  console.log(`published ${path.join(dir, "embassy-chain.json")}`);
}

const EXPECTED = {
  EmbassyRegistry: "0x5FbDB2315678afecb367f032d93F642f64180aa3",
  EmbassyJobs: "0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512",
  EmbassyAgreements: "0x9fE46736679d2D9a65F0992F2272dE9f3c7fa6e0",
};

async function main() {
  if (network.name !== "localhost") throw new Error(`local deploy only (network ${network.name})`);
  const chainId = Number((await ethers.provider.getNetwork()).chainId);
  const code = await ethers.provider.getCode(EXPECTED.EmbassyRegistry);
  if (code !== "0x") {
    console.log(`Embassy contracts already on this chain at ${EXPECTED.EmbassyRegistry} — nothing to deploy.`);
    publish(chainId, 1);
    return;
  }
  const [deployer] = await ethers.getSigners();
  if ((await ethers.provider.getTransactionCount(deployer.address)) !== 0) {
    throw new Error("account #0 already sent transactions: the deterministic addresses no longer apply — restart the hardhat container");
  }
  const registry = await (await ethers.getContractFactory("EmbassyRegistry")).deploy(deployer.address);
  const jobs = await (await ethers.getContractFactory("EmbassyJobs")).deploy(await registry.getAddress(), deployer.address);
  const agreements = await (await ethers.getContractFactory("EmbassyAgreements")).deploy(await registry.getAddress(), deployer.address);
  const got = {
    EmbassyRegistry: await registry.getAddress(),
    EmbassyJobs: await jobs.getAddress(),
    EmbassyAgreements: await agreements.getAddress(),
  };
  for (const [name, addr] of Object.entries(EXPECTED)) {
    if (got[name] !== addr) throw new Error(`${name} deployed at ${got[name]}, expected ${addr}`);
    console.log(`✓ ${name.padEnd(17)} ${addr}`);
  }
  const startBlock = (await registry.deploymentTransaction().wait()).blockNumber;
  publish(chainId, startBlock);
}

main().catch((e) => { console.error(e); process.exit(1); });
