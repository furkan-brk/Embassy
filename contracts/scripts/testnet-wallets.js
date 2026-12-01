// Throwaway wallets for the live-chain check (dev/embassy/testnet-check.sh).
//
// Generates one wallet per WALLET_GAS entry, funds each from the first
// configured account (DEPLOYER_PRIVATE_KEY on monad_testnet) with
// gas * gasPrice * GAS_MARGIN, and writes {address, privateKey} to WALLETS_OUT
// (a temp file outside the repo that the caller deletes). Keys are never
// printed.
//
//   WALLET_GAS   "name:gas,name:gas,..." e.g. "smoke:2000000,benchReq:25000000"
//   NODE_GAS     gas budget per node wallet funded by the Go tests (reported as
//                NODE_FUND_WEI so the caller can pass it on); default 3000000
//   GAS_MARGIN   default 1.5
//   ESTIMATE=1   print the cost and stop without sending anything
//
//   npx hardhat run scripts/testnet-wallets.js --network monad_testnet
const fs = require("fs");
const { ethers, network } = require("hardhat");

function parseGas(spec) {
  return spec.split(",").map((s) => s.trim()).filter(Boolean).map((s) => {
    const [name, gas] = s.split(":");
    if (!name || !/^\d+$/.test(gas || "")) throw new Error(`WALLET_GAS entry "${s}" is not name:gas`);
    return { name, gas: BigInt(gas) };
  });
}

async function main() {
  const specs = parseGas(process.env.WALLET_GAS || "");
  const nodeGas = BigInt(process.env.NODE_GAS || "3000000");
  const nodes = BigInt(process.env.NODE_COUNT || "4");
  const marginPct = BigInt(Math.round(Number(process.env.GAS_MARGIN || "1.5") * 100));
  const fee = await ethers.provider.getFeeData();
  const gasPrice = fee.maxFeePerGas || fee.gasPrice;
  if (!gasPrice) throw new Error("no gas price from the RPC");
  const cost = (gas) => (gas * gasPrice * marginPct) / 100n;

  const [funder] = await ethers.getSigners();
  const balance = await ethers.provider.getBalance(funder.address);
  const nodeFund = cost(nodeGas);
  const total = specs.reduce((a, s) => a + cost(s.gas), 0n) + nodeFund * nodes;
  console.log(`network      : ${network.name} (chain ${(await ethers.provider.getNetwork()).chainId})`);
  console.log(`funder       : ${funder.address}  balance ${ethers.formatEther(balance)}`);
  console.log(`gas price    : ${ethers.formatUnits(gasPrice, "gwei")} gwei (x${Number(marginPct) / 100} margin)`);
  for (const s of specs) console.log(`  wallet ${s.name.padEnd(9)} ${ethers.formatEther(cost(s.gas))}`);
  console.log(`  node wallets ${nodes} x ${ethers.formatEther(nodeFund)} (funded by the Go tests)`);
  console.log(`estimated total: ${ethers.formatEther(total)} (+ contract deploy if not deployed yet)`);
  if (process.env.ESTIMATE === "1") return;
  if (balance < total) throw new Error(`funder balance ${ethers.formatEther(balance)} < estimated ${ethers.formatEther(total)}`);

  const out = process.env.WALLETS_OUT;
  if (!out) throw new Error("WALLETS_OUT is required");
  const wallets = {};
  for (const s of specs) {
    const w = ethers.Wallet.createRandom();
    const tx = await funder.sendTransaction({ to: w.address, value: cost(s.gas) });
    const r = await tx.wait();
    if (r.status !== 1) throw new Error(`funding ${s.name} failed (${tx.hash})`);
    wallets[s.name] = { address: w.address, privateKey: w.privateKey };
    console.log(`  funded ${s.name.padEnd(9)} ${w.address}  ${tx.hash}`);
  }
  fs.writeFileSync(out, JSON.stringify({ wallets, nodeFundWei: nodeFund.toString() }), { mode: 0o600 });
}

main().catch((e) => { console.error(e.message || e); process.exit(1); });
