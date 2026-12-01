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
// The hardhat node keeps its state in memory: restarting the container starts
// a new chain, so the nodes' listener checkpoints and registrations must be
// reset too (docker compose down -v for the demo).
const { ethers, network } = require("hardhat");

const EXPECTED = {
  EmbassyRegistry: "0x5FbDB2315678afecb367f032d93F642f64180aa3",
  EmbassyJobs: "0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512",
  EmbassyAgreements: "0x9fE46736679d2D9a65F0992F2272dE9f3c7fa6e0",
};

async function main() {
  if (network.name !== "localhost") throw new Error(`local deploy only (network ${network.name})`);
  const code = await ethers.provider.getCode(EXPECTED.EmbassyRegistry);
  if (code !== "0x") {
    console.log(`Embassy contracts already on this chain at ${EXPECTED.EmbassyRegistry} — nothing to do.`);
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
}

main().catch((e) => { console.error(e); process.exit(1); });
