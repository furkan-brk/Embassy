// Coverage gate for the Embassy contracts (ClickUp #15, ADR docs/mimari/rfc/zincir-federasyonu.md).
// Reads coverage/coverage-summary.json produced by `npx hardhat coverage` (istanbul
// json-summary reporter, see .solcover.js) and requires 100% lines AND branches for every
// contracts/Embassy*.sol file. Older contracts are intentionally not gated.
//
// Usage: npx hardhat coverage && node scripts/check-coverage.js
const fs = require("fs");
const path = require("path");

const SUMMARY = path.join(__dirname, "..", "coverage", "coverage-summary.json");
const REQUIRED = 100;
const METRICS = ["lines", "branches"];
// Fail loudly if a gated contract silently drops out of the report.
const MUST_EXIST = ["EmbassyRegistry.sol", "EmbassyJobs.sol", "EmbassyAgreements.sol"];

function main() {
  if (!fs.existsSync(SUMMARY)) {
    console.error(`coverage summary not found: ${SUMMARY}\nrun \`npx hardhat coverage\` first`);
    process.exit(2);
  }
  const summary = JSON.parse(fs.readFileSync(SUMMARY, "utf8"));
  const files = Object.keys(summary).filter((f) => /(^|[\\/])Embassy[^\\/]*\.sol$/.test(f));
  if (files.length === 0) {
    console.error("no Embassy*.sol entries in the coverage summary");
    process.exit(2);
  }

  const seen = new Set(files.map((f) => path.basename(f)));
  const missing = MUST_EXIST.filter((n) => !seen.has(n));
  if (missing.length) {
    console.error(`missing from coverage summary: ${missing.join(", ")}`);
    process.exit(2);
  }

  let failed = false;
  for (const file of files.sort()) {
    const name = path.basename(file);
    const parts = METRICS.map((m) => {
      const { pct, covered, total } = summary[file][m];
      // istanbul reports pct "Unknown"/100 for total 0 (e.g. interfaces) — treat as covered.
      const ok = total === 0 || pct >= REQUIRED;
      if (!ok) failed = true;
      return `${m} ${covered}/${total} (${total === 0 ? "n/a" : pct + "%"})${ok ? "" : " ✗"}`;
    });
    console.log(`${name.padEnd(22)} ${parts.join("  ")}`);
  }

  if (failed) {
    console.error(`\nEmbassy coverage gate FAILED: ${METRICS.join(" + ")} must be ${REQUIRED}%`);
    process.exit(1);
  }
  console.log(`\nEmbassy coverage gate passed (${METRICS.join(" + ")} = ${REQUIRED}%).`);
}

main();
