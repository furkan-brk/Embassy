// SPDX-License-Identifier: LicenseRef-PolyForm-Strict-1.0.0
pragma solidity 0.8.24;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/access/Ownable2Step.sol";
import "@openzeppelin/contracts/utils/Pausable.sol";
import "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import "./IEmbassyRegistry.sol";

/**
 * @title  EmbassyRegistry (v2)
 * @notice Directory of Agent Tale federation nodes (institutions). Each node wallet
 *         publishes its X25519 encryption public key, its read-only blob endpoint and
 *         a display name. Nodes discover each other with a cheap `eth_call`.
 *
 * Rules (docs/mimari/rfc/zincir-federasyonu.md §3.1):
 *  - A node only ever changes its own record; the owner has no power over records.
 *  - `keyVersion` increments on every register and every rotation and is NEVER reset,
 *    so a ciphertext bound to an old version can never become valid again.
 *  - `pause()` only blocks new registrations; updates and deregistration stay open.
 *  - `renounceOwnership()` is disabled: an ownerless registry could never be unpaused.
 *  - `blobEndpoint` / `displayName` reject ASCII control bytes (0x00–0x1F, 0x7F) so they
 *    cannot smuggle CR/LF or NULs into logs, headers or UIs. Scheme (https) is checked off-chain.
 *  - No proxy / upgrade path: a new version is a new deployment.
 *
 * v2 — identity model (docs/mimari/embassy/adr/ADR-K01, ADR-K02):
 *  - OWNER: the institution's external wallet. Pays no gas, only signs EIP-712 messages
 *    (domain "EmbassyRegistry" / "2"). Bound to the node at the first `register` and never
 *    replaced afterwards: a re-registration must be signed by the same owner, so a stolen
 *    operator key cannot deregister and re-bind the node to an owner it controls.
 *  - OPERATOR: the node wallet = the record key = msg.sender. Sends every transaction.
 *  - OFFICER: wallets the owner authorised to sign agreement/report decisions
 *    (`setOfficer`), read by EmbassyAgreements through `isOfficer`.
 *  - `freezeNode` is the owner's emergency stop: anyone may relay the owner's signature
 *    (it works while paused), the node becomes inactive and can never register again.
 *  - Every owner signature carries `ownerNonce[node]` (consumed on use) and a deadline.
 */
contract EmbassyRegistry is IEmbassyRegistry, EIP712, Ownable2Step, Pausable {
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

    /// @notice EIP-712 type hashes of the owner-signed messages (ADR-K01 §2, ADR-K02 §2.1).
    bytes32 public constant REGISTER_NODE_TYPEHASH =
        keccak256("RegisterNode(address node,address owner,bytes32 encPubKey,uint256 nonce,uint256 deadline)");
    bytes32 public constant SET_OFFICER_TYPEHASH =
        keccak256("SetOfficer(address node,address officer,bool active,uint256 nonce,uint256 deadline)");
    bytes32 public constant FREEZE_NODE_TYPEHASH =
        keccak256("FreezeNode(address node,uint256 nonce,uint256 deadline)");

    /// @notice node(operator) => owner. Set at the first registration, never changed.
    mapping(address => address) public ownerOf;
    /// @notice node => nonce the next owner signature for this node must carry.
    mapping(address => uint256) public ownerNonce;
    /// @notice node => officer => authorised.
    mapping(address => mapping(address => bool)) public isOfficer;
    /// @notice node => frozen by its owner (permanent; the node can never register again).
    mapping(address => bool) public frozen;

    event NodeRegistered(address indexed node, bytes32 encPubKey, uint32 keyVersion, string blobEndpoint, string displayName);
    event NodeKeyRotated(address indexed node, bytes32 encPubKey, uint32 keyVersion, bool compromised);
    event NodeUpdated(address indexed node, string blobEndpoint, string displayName);
    event NodeDeregistered(address indexed node);
    event NodeOwnerBound(address indexed node, address indexed owner);
    event OfficerSet(address indexed node, address indexed officer, bool active, uint256 nonce);
    event NodeFrozen(address indexed node, address indexed owner);

    error NodeAlreadyActive();
    error NodeNotActive();
    error ZeroEncKey();
    error InvalidEndpoint();
    error InvalidDisplayName();
    error RenounceDisabled();
    error ZeroOwner();
    error OwnerIsOperator();
    error OwnerMismatch();
    error SignatureExpired();
    error InvalidSignature();
    error NodeIsFrozen();
    error InvalidOfficer();
    error UnknownNode();

    /// @param initialOwner Contract owner allowed to pause/unpause (two-step transferable).
    ///                     Unrelated to the per-node owners of ADR-K01.
    constructor(address initialOwner) EIP712("EmbassyRegistry", "2") Ownable(initialOwner) {}

    modifier onlyActiveNode() {
        if (!nodes[msg.sender].active) revert NodeNotActive();
        _;
    }

    // ── Node lifecycle ──────────────────────────────────────────────────────

    /**
     * @notice Register (or re-register after `deregister`) the caller as a node, bound to
     *         `nodeOwner`, who signs RegisterNode(node, owner, encPubKey, nonce, deadline).
     * @dev    keyVersion = previous + 1 (1 on first registration); never reset.
     * @param encPubKey    X25519 public key, must be non-zero.
     * @param blobEndpoint https base URL of the node's blob endpoint (1..256 bytes).
     * @param displayName  Institution display name (1..64 bytes).
     * @param nodeOwner    Owner wallet; != 0, != caller, and equal to the bound owner on
     *                     re-registration.
     * @param deadline     Last block timestamp the signature is valid at.
     * @param ownerSig     65-byte EIP-712 signature of the owner.
     */
    function register(
        bytes32 encPubKey,
        string calldata blobEndpoint,
        string calldata displayName,
        address nodeOwner,
        uint256 deadline,
        bytes calldata ownerSig
    ) external whenNotPaused {
        Node storage n = nodes[msg.sender];
        if (n.active) revert NodeAlreadyActive();
        if (frozen[msg.sender]) revert NodeIsFrozen();
        if (encPubKey == bytes32(0)) revert ZeroEncKey();
        _checkEndpoint(blobEndpoint);
        _checkDisplayName(displayName);
        _bindOwner(nodeOwner, encPubKey, deadline, ownerSig);

        uint32 version = n.keyVersion + 1;
        n.encPubKey = encPubKey;
        n.keyVersion = version;
        n.active = true;
        n.keyCompromised = false;
        n.updatedAt = uint64(block.timestamp);
        n.blobEndpoint = blobEndpoint;
        n.displayName = displayName;

        emit NodeRegistered(msg.sender, encPubKey, version, blobEndpoint, displayName);
        emit NodeOwnerBound(msg.sender, nodeOwner);
    }

    /**
     * @notice Add or remove an officer of the caller (ADR-K02 §2.1). The caller's owner
     *         signs SetOfficer(node, officer, active, nonce, deadline).
     * @param officer  Officer wallet; != 0 and != the caller (an operator is never an officer).
     * @param active   True to authorise, false to revoke.
     * @param deadline Last block timestamp the signature is valid at.
     * @param ownerSig 65-byte EIP-712 signature of the caller's owner.
     */
    function setOfficer(address officer, bool active, uint256 deadline, bytes calldata ownerSig)
        external
        onlyActiveNode
    {
        if (officer == address(0) || officer == msg.sender) revert InvalidOfficer();
        uint256 nonce = ownerNonce[msg.sender];
        _requireOwnerSig(
            ownerOf[msg.sender],
            keccak256(abi.encode(SET_OFFICER_TYPEHASH, msg.sender, officer, active, nonce, deadline)),
            deadline,
            ownerSig
        );
        ownerNonce[msg.sender] = nonce + 1;
        isOfficer[msg.sender][officer] = active;
        emit OfficerSet(msg.sender, officer, active, nonce);
    }

    /**
     * @notice Emergency stop by the node's owner (ADR-K01 §2.4): anyone may submit the
     *         owner's FreezeNode(node, nonce, deadline) signature, so the owner needs no gas.
     *         Works while paused. The node becomes inactive and can never register again.
     * @param node     Node (operator) address.
     * @param deadline Last block timestamp the signature is valid at.
     * @param ownerSig 65-byte EIP-712 signature of the node's owner.
     */
    function freezeNode(address node, uint256 deadline, bytes calldata ownerSig) external {
        address nodeOwner = ownerOf[node];
        if (nodeOwner == address(0)) revert UnknownNode();
        if (frozen[node]) revert NodeIsFrozen();
        uint256 nonce = ownerNonce[node];
        _requireOwnerSig(
            nodeOwner,
            keccak256(abi.encode(FREEZE_NODE_TYPEHASH, node, nonce, deadline)),
            deadline,
            ownerSig
        );
        ownerNonce[node] = nonce + 1;
        frozen[node] = true;
        Node storage n = nodes[node];
        n.active = false;
        n.updatedAt = uint64(block.timestamp);
        emit NodeFrozen(node, nodeOwner);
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

    /// @notice EIP-712 domain separator (name "EmbassyRegistry", version "2").
    function domainSeparator() external view returns (bytes32) {
        return _domainSeparatorV4();
    }

    // ── Internal ────────────────────────────────────────────────────────────

    /// @dev Owner checks + RegisterNode signature for `register` (split out for the stack).
    function _bindOwner(address nodeOwner, bytes32 encPubKey, uint256 deadline, bytes calldata ownerSig) private {
        if (nodeOwner == address(0)) revert ZeroOwner();
        if (nodeOwner == msg.sender) revert OwnerIsOperator();
        address bound = ownerOf[msg.sender];
        if (bound != address(0) && bound != nodeOwner) revert OwnerMismatch();
        uint256 nonce = ownerNonce[msg.sender];
        _requireOwnerSig(
            nodeOwner,
            keccak256(abi.encode(REGISTER_NODE_TYPEHASH, msg.sender, nodeOwner, encPubKey, nonce, deadline)),
            deadline,
            ownerSig
        );
        ownerNonce[msg.sender] = nonce + 1;
        ownerOf[msg.sender] = nodeOwner;
    }

    /// @dev Deadline, then signature shape (malformed or high-s → InvalidSignature),
    ///      then signer == expected. Nonce bookkeeping is the caller's.
    function _requireOwnerSig(address expected, bytes32 structHash, uint256 deadline, bytes calldata sig)
        private
        view
    {
        if (block.timestamp > deadline) revert SignatureExpired();
        (address signer, ECDSA.RecoverError err, ) = ECDSA.tryRecover(_hashTypedDataV4(structHash), sig);
        if (err != ECDSA.RecoverError.NoError || signer != expected) revert InvalidSignature();
    }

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
