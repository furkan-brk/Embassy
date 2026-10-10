// SPDX-License-Identifier: MIT
pragma solidity 0.8.24;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/access/Ownable2Step.sol";
import "@openzeppelin/contracts/utils/Pausable.sol";
import "./IEmbassyRegistry.sol";

/**
 * @title  EmbassyRegistry
 * @notice Directory of Agent Tale federation nodes (institutions). Each node wallet
 *         publishes its X25519 encryption public key, its read-only blob endpoint and
 *         a display name. Nodes discover each other with a cheap `eth_call`.
 *
 * Rules (docs/rfc/zincir-federasyonu.md §3.1):
 *  - A node only ever changes its own record; the owner has no power over records.
 *  - `keyVersion` increments on every register and every rotation and is NEVER reset,
 *    so a ciphertext bound to an old version can never become valid again.
 *  - `pause()` only blocks new registrations; updates and deregistration stay open.
 *  - `renounceOwnership()` is disabled: an ownerless registry could never be unpaused.
 *  - `blobEndpoint` / `displayName` reject ASCII control bytes (0x00–0x1F, 0x7F) so they
 *    cannot smuggle CR/LF or NULs into logs, headers or UIs. Scheme (https) is checked off-chain.
 *  - No proxy / upgrade path: a new version is a new deployment.
 */
contract EmbassyRegistry is IEmbassyRegistry, Ownable2Step, Pausable {
    /// @notice Maximum byte length of `blobEndpoint`.
    uint256 public constant MAX_ENDPOINT_BYTES = 256;
    /// @notice Maximum byte length of `displayName`.
    uint256 public constant MAX_DISPLAY_NAME_BYTES = 64;

    struct Node {
        bytes32 encPubKey;      // X25519 public key (32 bytes), never 0 once registered
        uint32  keyVersion;     // ++ on register and on every rotation; never reset
        bool    active;
        bool    keyCompromised; // true if the latest rotation was an emergency rotation
        uint64  updatedAt;      // keyVersion/active/keyCompromised/updatedAt share one slot
        string  blobEndpoint;   // https://… (1..256 bytes; blob GET only)
        string  displayName;    // institution name (1..64 bytes) — see ADR §10 KVKK note
    }

    /// @notice Node records keyed by node wallet (msg.sender at registration).
    mapping(address => Node) public nodes;

    event NodeRegistered(address indexed node, bytes32 encPubKey, uint32 keyVersion, string blobEndpoint, string displayName);
    event NodeKeyRotated(address indexed node, bytes32 encPubKey, uint32 keyVersion, bool compromised);
    event NodeUpdated(address indexed node, string blobEndpoint, string displayName);
    event NodeDeregistered(address indexed node);

    error NodeAlreadyActive();
    error NodeNotActive();
    error ZeroEncKey();
    error InvalidEndpoint();
    error InvalidDisplayName();
    error RenounceDisabled();

    /// @param initialOwner Owner allowed to pause/unpause (two-step transferable).
    constructor(address initialOwner) Ownable(initialOwner) {}

    modifier onlyActiveNode() {
        if (!nodes[msg.sender].active) revert NodeNotActive();
        _;
    }

    // ── Node lifecycle ──────────────────────────────────────────────────────

    /**
     * @notice Register (or re-register after `deregister`) the caller as a node.
     * @dev    keyVersion = previous + 1 (1 on first registration); never reset.
     * @param encPubKey    X25519 public key, must be non-zero.
     * @param blobEndpoint https base URL of the node's blob endpoint (1..256 bytes).
     * @param displayName  Institution display name (1..64 bytes).
     */
    function register(bytes32 encPubKey, string calldata blobEndpoint, string calldata displayName)
        external
        whenNotPaused
    {
        Node storage n = nodes[msg.sender];
        if (n.active) revert NodeAlreadyActive();
        if (encPubKey == bytes32(0)) revert ZeroEncKey();
        _checkEndpoint(blobEndpoint);
        _checkDisplayName(displayName);

        uint32 version = n.keyVersion + 1;
        n.encPubKey = encPubKey;
        n.keyVersion = version;
        n.active = true;
        n.keyCompromised = false;
        n.updatedAt = uint64(block.timestamp);
        n.blobEndpoint = blobEndpoint;
        n.displayName = displayName;

        emit NodeRegistered(msg.sender, encPubKey, version, blobEndpoint, displayName);
    }

    /**
     * @notice Rotate the caller's encryption key. Active nodes only.
     * @param newEncPubKey New X25519 public key, must be non-zero.
     * @param compromised  True for an emergency rotation (old key leaked).
     */
    function rotateKey(bytes32 newEncPubKey, bool compromised) external onlyActiveNode {
        if (newEncPubKey == bytes32(0)) revert ZeroEncKey();
        Node storage n = nodes[msg.sender];
        uint32 version = n.keyVersion + 1;
        n.encPubKey = newEncPubKey;
        n.keyVersion = version;
        n.keyCompromised = compromised;
        n.updatedAt = uint64(block.timestamp);
        emit NodeKeyRotated(msg.sender, newEncPubKey, version, compromised);
    }

    /// @notice Replace the caller's blob endpoint. Active nodes only.
    /// @param blobEndpoint New endpoint (1..256 bytes).
    function updateEndpoint(string calldata blobEndpoint) external onlyActiveNode {
        _checkEndpoint(blobEndpoint);
        Node storage n = nodes[msg.sender];
        n.blobEndpoint = blobEndpoint;
        n.updatedAt = uint64(block.timestamp);
        emit NodeUpdated(msg.sender, blobEndpoint, n.displayName);
    }

    /// @notice Replace the caller's display name. Active nodes only.
    /// @param displayName New display name (1..64 bytes).
    function updateDisplayName(string calldata displayName) external onlyActiveNode {
        _checkDisplayName(displayName);
        Node storage n = nodes[msg.sender];
        n.displayName = displayName;
        n.updatedAt = uint64(block.timestamp);
        emit NodeUpdated(msg.sender, n.blobEndpoint, displayName);
    }

    /// @notice Mark the caller inactive. keyVersion is kept; open jobs can still be closed.
    function deregister() external onlyActiveNode {
        Node storage n = nodes[msg.sender];
        n.active = false;
        n.updatedAt = uint64(block.timestamp);
        emit NodeDeregistered(msg.sender);
    }

    // ── Views ───────────────────────────────────────────────────────────────

    /// @inheritdoc IEmbassyRegistry
    function isActive(address node) external view returns (bool) {
        return nodes[node].active;
    }

    /// @inheritdoc IEmbassyRegistry
    function keyVersionOf(address node) external view returns (uint32) {
        return nodes[node].keyVersion;
    }

    // ── Emergency stop ──────────────────────────────────────────────────────

    /// @notice Block new registrations (owner only).
    function pause() external onlyOwner {
        _pause();
    }

    /// @notice Re-allow registrations (owner only).
    function unpause() external onlyOwner {
        _unpause();
    }

    /// @notice Always reverts: renouncing would leave the registry unable to unpause.
    function renounceOwnership() public pure override {
        revert RenounceDisabled();
    }

    // ── Internal ────────────────────────────────────────────────────────────

    function _checkEndpoint(string calldata s) private pure {
        uint256 len = bytes(s).length;
        if (len == 0 || len > MAX_ENDPOINT_BYTES || _hasControlByte(s)) revert InvalidEndpoint();
    }

    function _checkDisplayName(string calldata s) private pure {
        uint256 len = bytes(s).length;
        if (len == 0 || len > MAX_DISPLAY_NAME_BYTES || _hasControlByte(s)) revert InvalidDisplayName();
    }

    /// @dev True if `s` contains an ASCII control byte (< 0x20 or 0x7F). UTF-8 multibyte
    ///      sequences only use bytes >= 0x80, so non-ASCII text is unaffected.
    function _hasControlByte(string calldata s) private pure returns (bool) {
        bytes calldata b = bytes(s);
        uint256 len = b.length;
        for (uint256 i; i < len; ) {
            bytes1 c = b[i];
            if (c < 0x20 || c == 0x7f) return true;
            unchecked { ++i; }
        }
        return false;
    }
}
