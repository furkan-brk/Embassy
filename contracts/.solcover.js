// solidity-coverage config. json-summary feeds scripts/check-coverage.js, which gates
// only Embassy*.sol at 100% lines + branches (the older contracts are reported, not gated).
module.exports = {
  istanbulReporter: ["html", "lcov", "text", "json", "json-summary"],
};
