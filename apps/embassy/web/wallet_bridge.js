// MetaMask / EIP-1193 Web3 Bridge — window.agentTaleWallet.
// Loaded as an external script so strict CSP (script-src 'self' 'wasm-unsafe-eval',
// without 'unsafe-inline') runs with zero console violations (F-UI-19, NFR-K4).
window.agentTaleWallet = {
  /**
   * Synchronous check: true if a Web3 provider (MetaMask or compatible)
   * is injected into the page. Called by Flutter before showing the
   * connect button to decide whether to surface the install/redirect flow.
   */
  isAvailable: function () {
    return !!window.ethereum;
  },

  /**
   * Opens [url] in a new tab (noopener for security). Used by Flutter
   * to redirect mobile users to MetaMask's in-app browser deep link,
   * or desktop users to the MetaMask install page.
   */
  openUrl: function (url) {
    window.open(url, '_blank', 'noopener,noreferrer');
  },

  /**
   * Requests the user's MetaMask accounts (shows popup if not connected).
   * Returns the first (active) account address as a lowercase string.
   * Throws if MetaMask / a Web3 provider is not available.
   */
  requestAccounts: async function () {
    if (!window.ethereum) {
      throw new Error('MetaMask not installed. Please install MetaMask to continue.');
    }
    const accounts = await window.ethereum.request({ method: 'eth_requestAccounts' });
    if (!accounts || accounts.length === 0) {
      throw new Error('No accounts returned from MetaMask.');
    }
    return accounts[0].toLowerCase();
  },

  /**
   * Silently checks which accounts MetaMask currently exposes (no popup).
   * Returns the first account address as a lowercase string, or empty string
   * if no accounts are connected or MetaMask is unavailable.
   */
  getAccounts: async function () {
    if (!window.ethereum) return '';
    try {
      const accounts = await window.ethereum.request({ method: 'eth_accounts' });
      if (accounts && accounts.length > 0) {
        return accounts[0].toLowerCase();
      }
    } catch (e) {
      console.warn('getAccounts failed:', e);
    }
    return '';
  },

  /**
   * Signs an arbitrary message with the user's wallet.
   * @param {string} message  — the nonce / message to sign
   * @param {string} address  — the signer's wallet address
   * Returns the hex signature string.
   * Throws if MetaMask is unavailable.
   */
  personalSign: async function (message, address) {
    if (!window.ethereum) {
      throw new Error('MetaMask not installed.');
    }
    const signature = await window.ethereum.request({
      method: 'personal_sign',
      params: [message, address],
    });
    return signature;
  },

  signTypedData: async function (data, address) {
    if (!window.ethereum) throw new Error('MetaMask not installed.');
    return window.ethereum.request({
      method: 'eth_signTypedData_v4',
      params: [address, data],
    });
  },

  /**
   * Attempts to switch MetaMask to Monad Testnet (ChainID 10143 / 0x279F).
   * If the chain is not yet added it prompts the user to add it.
   */
  switchToMonad: async function () {
    if (!window.ethereum) return;

    const MONAD_CHAIN_ID = '0x279F'; // 10143 decimal

    try {
      await window.ethereum.request({
        method: 'wallet_switchEthereumChain',
        params: [{ chainId: MONAD_CHAIN_ID }],
      });
    } catch (switchError) {
      // 4902 = chain not added yet
      if (switchError.code === 4902) {
        await window.ethereum.request({
          method: 'wallet_addEthereumChain',
          params: [{
            chainId: MONAD_CHAIN_ID,
            chainName: 'Monad Testnet',
            nativeCurrency: {
              name: 'MON',
              symbol: 'MON',
              decimals: 18,
            },
            rpcUrls: ['https://testnet-rpc.monad.xyz'],
            blockExplorerUrls: ['https://explorer.monad.xyz'],
          }],
        });
      } else {
        // Non-critical: log and continue — login still works without chain switch
        console.warn('Monad chain switch failed (code ' + switchError.code + '):', switchError.message);
      }
    }
  },

  /**
   * Reads the wallet's currently active chain ID. Returns the raw
   * MetaMask payload — Flutter parses both hex ('0x279F') and decimal
   * ('10143') forms.
   * Returns empty string if MetaMask is unavailable.
   */
  getChainId: async function () {
    if (!window.ethereum) return '';
    try {
      const id = await window.ethereum.request({ method: 'eth_chainId' });
      return typeof id === 'string' ? id : '';
    } catch (e) {
      console.warn('getChainId failed:', e);
      return '';
    }
  },

  /**
   * Subscribes to MetaMask's chainChanged event. Calls [callback]
   * with the raw chain ID string each time the user switches networks.
   * Idempotent — re-binding replaces any previous handler.
   */
  onChainChanged: function (callback) {
    if (!window.ethereum) return;
    if (this._chainChangedHandler) {
      window.ethereum.removeListener('chainChanged', this._chainChangedHandler);
    }
    this._chainChangedHandler = function (chainId) {
      try { callback(chainId); } catch (e) { console.warn('chainChanged cb', e); }
    };
    window.ethereum.on('chainChanged', this._chainChangedHandler);
  },

  /**
   * Sends MON tokens to a recipient address (credit top-up / purchase).
   * @param {string} toAddress   — recipient wallet
   * @param {string} amountWei   — amount in wei as hex string (e.g. "0xDE0B6B3A7640000" for 1 MON)
   * Returns the transaction hash string.
   */
  sendTransaction: async function (toAddress, amountWei) {
    if (!window.ethereum) {
      throw new Error('MetaMask not detected.');
    }
    const accounts = await window.ethereum.request({ method: 'eth_requestAccounts' });
    const txHash = await window.ethereum.request({
      method: 'eth_sendTransaction',
      params: [{
        from: accounts[0],
        to: toAddress,
        value: amountWei,
        chainId: '0x279F',
      }],
    });
    return txHash;
  },
};
