require("@nomicfoundation/hardhat-toolbox");
require("dotenv").config();

const DEPLOYER_KEY = process.env.DEPLOYER_PRIVATE_KEY ||
  "0x0000000000000000000000000000000000000000000000000000000000000001";

/** @type import('hardhat/config').HardhatUserConfig */
module.exports = {
  solidity: {
    version: "0.8.24",
    settings: {
      optimizer: { enabled: true, runs: 200 },
      evmVersion: "cancun",
    },
  },
  networks: {
    // HARDHAT_RPC_URL: the compose "chain" profile points the deploy step at
    // http://hardhat:8545 (F-CHN-08).
    localhost: { url: process.env.HARDHAT_RPC_URL || "http://127.0.0.1:8545", chainId: 31337 },
    monad_testnet: {
      url: process.env.MONAD_RPC_URL || "https://testnet-rpc.monad.xyz",
      chainId: 10143,
      accounts: [DEPLOYER_KEY],
    },
  },
};
