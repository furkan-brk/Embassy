// SPDX-License-Identifier: LicenseRef-PolyForm-Strict-1.0.0
pragma solidity 0.8.24;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/access/Ownable2Step.sol";
import "@openzeppelin/contracts/utils/Pausable.sol";
import "./IEmbassyRegistry.sol";

/**
 * @title  EmbassyJobs
 * @notice Signal/control plane between Agent Tale federation nodes: directional,
 *         bilateral usage agreements ("links") and cross-node jobs. No payload ever
 *         touches the chain — only hashes, blob ids and padded sizes
 *         (docs/mimari/rfc/zincir-federasyonu.md §3.2–§3.3).
 *
 * Links (`links[from][to]`, from = A = caller of tools, to = B = tool owner):
 *   A proposes → B accepts, counters or rejects; a counter takes effect only when A
 *   accepts it. Both accepts carry `expectedScopeHash` so nobody can be front-run into
 *   agreeing to a scope they did not see (`ScopeMismatch`). B may additionally set a
 *   unilateral grant. Either side may withdraw/reject a pending offer and either side may
 *   revoke. Jobs created before a revoke can never be accepted again, not even after the
 *   link is re-activated (`revokedAtVersion`).
 *
 * Jobs: storage holds only what the contract itself reads (4 slots); blob ids, sizes,
 *   result flag and reject reason live in events. There is no on-chain deadline: B must
 *   `acceptJob` before running, A `cancelJob`s on timeout, both require `Open`, so
 *   exactly one of them wins.
 *
 * `pause()` blocks only calls that create new commitments (propose/counter/accept link,
 * createJob, acceptJob). Reject, cancel, complete, revoke and setGrant stay open so
 * in-flight work can always be closed. The owner has no function that touches link or
 * job data and `renounceOwnership()` is disabled. No proxy / upgrade path. No value transfer, no external write calls (only
 * view calls into the immutable registry) — hence no ReentrancyGuard.
 */
contract EmbassyJobs is Ownable2Step, Pausable {
    // ── Links ───────────────────────────────────────────────────────────────

    enum LinkState { None, Active, Revoked }      // agreement in force
    enum Pending   { None, Proposed, Countered }  // negotiation axis (may coexist with Active)

    struct Link {
        LinkState state;            // state + pending + version share one slot
        Pending   pending;
        uint32    version;          // ++ whenever the agreed scope or the grant changes
        bytes32   pendingScopeHash; // Proposed: A's proposal · Countered: B's counter
        bytes32   agreedScopeHash;  // scope both sides signed
        bytes32   grantScopeHash;   // B's unilateral extra grant (0x0 = none)
    }

    // ── Jobs ────────────────────────────────────────────────────────────────

    enum JobState { None, Open, Accepted, Rejected, Cancelled, Completed }

    struct Job {
        address  from;          // from + state + linkVersion + toKeyVersion share one slot
        JobState state;
        uint32   linkVersion;   // link version (=> scope) in force at creation
        uint32   toKeyVersion;  // recipient key version the payload is encrypted to
        address  to;
        bytes32  payloadHash;   // keccak256(encrypted envelope)
        bytes32  resultHash;
    }

    /// @notice Registry queried for node activity and current key version.
    IEmbassyRegistry public immutable registry;

    /// @notice links[from][to].
    mapping(address => mapping(address => Link)) public links;

    /// @notice Jobs by id.
    mapping(uint256 => Job) public jobs;

    /// @notice Number of jobs each sender has created; the next job uses the current value.
    mapping(address => uint64) public senderNonce;

    /// @notice revokedAtVersion[from][to]: link version recorded by the last revoke of an
    ///         Active link (0 = never revoked). `acceptJob` requires
    ///         `job.linkVersion >= revokedAtVersion`, so jobs created under an agreement that
    ///         was later revoked stay unacceptable after a re-activation. Kept outside `Link`
    ///         so the `links()` getter tuple is unchanged.
    mapping(address => mapping(address => uint32)) public revokedAtVersion;

    event LinkProposed(address indexed from, address indexed to, bytes32 scopeHash);
    event LinkCountered(address indexed from, address indexed to, bytes32 scopeHash);
    event LinkActivated(address indexed from, address indexed to, bytes32 agreedScopeHash, uint32 version);
    event LinkRejected(address indexed from, address indexed to, address by);
    event LinkGrantSet(address indexed from, address indexed to, bytes32 grantScopeHash, uint32 version);
    event LinkRevoked(address indexed from, address indexed to, address by, uint32 version);

    event JobCreated(uint256 indexed jobId, address indexed from, address indexed to, uint32 linkVersion,
                     uint32 toKeyVersion, bytes32 payloadHash, bytes32 payloadBlobId, uint32 payloadSize);
    event JobAccepted(uint256 indexed jobId, address indexed from, address indexed to);
    event JobRejected(uint256 indexed jobId, address indexed from, address indexed to, uint8 reasonCode);
    event JobCancelled(uint256 indexed jobId, address indexed from, address indexed to);
    event JobCompleted(uint256 indexed jobId, address indexed from, address indexed to,
                       bytes32 resultHash, bytes32 resultBlobId, uint32 resultSize, bool ok);

    error ZeroAddress();
    error SelfLink();
    error ZeroScopeHash();
    error NodeInactive(address node);
    error NotProposed();
    error NotCountered();
    error ScopeMismatch(bytes32 expected, bytes32 actual);
    error NotAuthorized();
    error NoPendingProposal();
    error NothingToRevoke();
    error LinkNotActive();
    error SelfJob();
    error ZeroPayloadHash();
    error ZeroPayloadSize();
    error ZeroResultHash();
    error StaleKeyVersion(uint32 provided, uint32 current);
    error NotJobSender();
    error NotJobRecipient();
    error JobNotOpen();
    error JobNotAccepted();
    error NotAContract(address account);
    error RenounceDisabled();

    /// @param registry_    EmbassyRegistry address (immutable, must hold code).
    /// @param initialOwner Owner allowed to pause/unpause (two-step transferable).
    constructor(IEmbassyRegistry registry_, address initialOwner) Ownable(initialOwner) {
        if (address(registry_) == address(0)) revert ZeroAddress();
        if (address(registry_).code.length == 0) revert NotAContract(address(registry_));
        registry = registry_;
    }

    // ── Links: A (from) side ────────────────────────────────────────────────

    /**
     * @notice Propose (or re-propose) the scope of link msg.sender → `to`. Overwrites
     *         any pending proposal/counter. An Active link stays in force until accepted.
     * @param to        Recipient node (tool owner).
     * @param scopeHash keccak256 of the JCS-canonical scope JSON (ADR §4), non-zero.
     */
    function proposeLink(address to, bytes32 scopeHash) external whenNotPaused {
        if (to == address(0)) revert ZeroAddress();
        if (to == msg.sender) revert SelfLink();
        if (scopeHash == bytes32(0)) revert ZeroScopeHash();
        _requireActive(msg.sender, to);

        Link storage l = links[msg.sender][to];
        l.pending = Pending.Proposed;
        l.pendingScopeHash = scopeHash;
        emit LinkProposed(msg.sender, to, scopeHash);
    }

    /**
     * @notice Accept B's counter-proposal on link msg.sender → `to`.
     * @param to                Recipient node.
     * @param expectedScopeHash The counter scope the caller reviewed; must equal the pending one.
     */
    function acceptCounter(address to, bytes32 expectedScopeHash) external whenNotPaused {
        Link storage l = links[msg.sender][to];
        if (l.pending != Pending.Countered) revert NotCountered();
        _activate(l, msg.sender, to, expectedScopeHash);
    }

    // ── Links: B (to) side ──────────────────────────────────────────────────

    /**
     * @notice Accept A's proposal on link `from` → msg.sender.
     * @param from              Proposing node.
     * @param expectedScopeHash The proposed scope the caller reviewed; must equal the pending one.
     */
    function acceptLink(address from, bytes32 expectedScopeHash) external whenNotPaused {
        Link storage l = links[from][msg.sender];
        if (l.pending != Pending.Proposed) revert NotProposed();
        _activate(l, from, msg.sender, expectedScopeHash);
    }

    /**
     * @notice Counter A's proposal on link `from` → msg.sender with a different scope.
     * @param from      Proposing node.
     * @param scopeHash Counter scope hash, non-zero.
     */
    function counterLink(address from, bytes32 scopeHash) external whenNotPaused {
        Link storage l = links[from][msg.sender];
        if (l.pending != Pending.Proposed) revert NotProposed();
        if (scopeHash == bytes32(0)) revert ZeroScopeHash();
        _requireActive(from, msg.sender);

        l.pending = Pending.Countered;
        l.pendingScopeHash = scopeHash;
        emit LinkCountered(from, msg.sender, scopeHash);
    }

    /**
     * @notice Set (or clear with 0x0) B's unilateral extra grant on an Active link
     *         `from` → msg.sender. Bumps the link version. Allowed while paused.
     * @dev    The grant is NOT cleared when the link is re-activated by a renegotiation
     *         (acceptLink / acceptCounter): it persists across scope changes until B sets it
     *         to 0x0 or either side revokes the link (revoke clears it).
     * @param from           Calling-side node.
     * @param grantScopeHash Grant scope hash, or 0x0 to remove the grant.
     */
    function setGrant(address from, bytes32 grantScopeHash) external {
        Link storage l = links[from][msg.sender];
        if (l.state != LinkState.Active) revert LinkNotActive();
        uint32 version = l.version + 1;
        l.grantScopeHash = grantScopeHash;
        l.version = version;
        emit LinkGrantSet(from, msg.sender, grantScopeHash, version);
    }

    // ── Links: either side ──────────────────────────────────────────────────

    /**
     * @notice Clear the pending offer on link `from` → `to`. Either party may call: the
     *         counterparty rejects it (B a Proposed, A a Countered) and the offering party
     *         withdraws its own (A a Proposed, B a Countered). The agreed state (if Active)
     *         is unchanged. `LinkRejected.by` tells the two apart. Allowed while paused.
     * @param from Link source (A).
     * @param to   Link target (B).
     */
    function rejectLink(address from, address to) external {
        if (msg.sender != from && msg.sender != to) revert NotAuthorized();
        Link storage l = links[from][to];
        if (l.pending == Pending.None) revert NoPendingProposal();

        l.pending = Pending.None;
        l.pendingScopeHash = bytes32(0);
        emit LinkRejected(from, to, msg.sender);
    }

    /**
     * @notice Close the link (Revoked, no pending, no grant). Either party may call when
     *         the link is Active or has a pending offer. Open jobs remain closable but can
     *         no longer be accepted — not even after a later re-activation. Bumps the version
     *         and records it in `revokedAtVersion` only if an agreement was in force.
     *         Allowed while paused.
     * @param from Link source (A).
     * @param to   Link target (B).
     */
    function revokeLink(address from, address to) external {
        if (msg.sender != from && msg.sender != to) revert NotAuthorized();
        Link storage l = links[from][to];
        bool wasActive = l.state == LinkState.Active;
        if (!wasActive && l.pending == Pending.None) revert NothingToRevoke();

        uint32 version = l.version;
        if (wasActive) {
            version += 1;
            l.version = version;
            revokedAtVersion[from][to] = version;
        }
        l.state = LinkState.Revoked;
        l.pending = Pending.None;
        l.pendingScopeHash = bytes32(0);
        l.grantScopeHash = bytes32(0);
        emit LinkRevoked(from, to, msg.sender, version);
    }

    // ── Jobs ────────────────────────────────────────────────────────────────

    /**
     * @notice Create a job on link msg.sender → `to`.
     * @dev    jobId derivation — Go clients MUST reproduce this byte-for-byte:
     *
     *           jobId = uint256(keccak256(abi.encode(
     *               uint256 block.chainid,
     *               address address(this),     // EmbassyJobs
     *               address from,              // msg.sender
     *               uint64  nonce              // senderNonce[from] BEFORE increment
     *           )))
     *
     *         i.e. keccak256 over four 32-byte left-padded words (128 bytes). The first job
     *         of a sender uses nonce 0. Per-sender nonces keep parallel createJob calls
     *         from contending on one counter slot (Monad parallel EVM) and the chainId +
     *         contract address keep ids unique across redeploys.
     * @param to           Recipient node (must have an Active link from the caller).
     * @param toKeyVersion Recipient key version the payload is encrypted to; must be current.
     * @param payloadHash  keccak256 of the padded encrypted envelope, non-zero.
     * @param payloadBlobId Random 32-byte blob id in the sender's blob store (event only).
     * @param payloadSize  Padded envelope length in bytes, non-zero (event only).
     * @return jobId       The derived job id.
     */
    function createJob(
        address to,
        uint32 toKeyVersion,
        bytes32 payloadHash,
        bytes32 payloadBlobId,
        uint32 payloadSize
    ) external whenNotPaused returns (uint256 jobId) {
        if (to == msg.sender) revert SelfJob();
        if (payloadHash == bytes32(0)) revert ZeroPayloadHash();
        if (payloadSize == 0) revert ZeroPayloadSize();
        Link storage l = links[msg.sender][to];
        if (l.state != LinkState.Active) revert LinkNotActive();
        _requireActive(msg.sender, to);
        uint32 current = registry.keyVersionOf(to);
        if (toKeyVersion != current) revert StaleKeyVersion(toKeyVersion, current);

        uint64 nonce = senderNonce[msg.sender];
        unchecked {
            senderNonce[msg.sender] = nonce + 1; // 2^64 jobs per sender is unreachable
        }
        jobId = uint256(keccak256(abi.encode(block.chainid, address(this), msg.sender, nonce)));

        uint32 linkVersion = l.version;
        jobs[jobId] = Job({
            from: msg.sender,
            state: JobState.Open,
            linkVersion: linkVersion,
            toKeyVersion: toKeyVersion,
            to: to,
            payloadHash: payloadHash,
            resultHash: bytes32(0)
        });

        emit JobCreated(jobId, msg.sender, to, linkVersion, toKeyVersion, payloadHash, payloadBlobId, payloadSize);
    }

    /**
     * @notice Recipient commits to running an Open job. Requires the link still Active, not
     *         revoked since the job was created (a re-activated link does not revive older
     *         jobs) and both nodes still registered. Races with `cancelJob`; exactly one wins.
     * @param jobId Job id.
     */
    function acceptJob(uint256 jobId) external whenNotPaused {
        Job storage j = _recipientJob(jobId);
        if (j.state != JobState.Open) revert JobNotOpen();
        address from = j.from;
        if (links[from][msg.sender].state != LinkState.Active) revert LinkNotActive();
        if (j.linkVersion < revokedAtVersion[from][msg.sender]) revert LinkNotActive();
        _requireActive(from, msg.sender);

        j.state = JobState.Accepted;
        emit JobAccepted(jobId, from, msg.sender);
    }

    /**
     * @notice Recipient rejects an Open job. Allowed while paused.
     * @param jobId      Job id.
     * @param reasonCode Free-form reason (ADR §3.3: 0 unspecified · 1 policy/scope · 2 quota ·
     *                   3 size · 4 link · 5 operator · 6 key revoked · 7 blob fetch/hash · 8 duplicate blob).
     */
    function rejectJob(uint256 jobId, uint8 reasonCode) external {
        Job storage j = _recipientJob(jobId);
        if (j.state != JobState.Open) revert JobNotOpen();
        j.state = JobState.Rejected;
        emit JobRejected(jobId, j.from, msg.sender, reasonCode);
    }

    /**
     * @notice Sender cancels an Open job (e.g. on its own timeout). Fails once accepted.
     *         Allowed while paused.
     * @param jobId Job id.
     */
    function cancelJob(uint256 jobId) external {
        Job storage j = jobs[jobId];
        if (j.from != msg.sender) revert NotJobSender();
        if (j.state != JobState.Open) revert JobNotOpen();
        j.state = JobState.Cancelled;
        emit JobCancelled(jobId, msg.sender, j.to);
    }

    /**
     * @notice Recipient publishes the result of an Accepted job. Allowed while paused.
     * @param jobId        Job id.
     * @param resultHash   keccak256 of the encrypted result envelope, non-zero.
     * @param resultBlobId Random blob id in the recipient's blob store (event only).
     * @param resultSize   Padded result envelope length (event only).
     * @param ok           Whether the tool call succeeded (event only).
     */
    function completeJob(uint256 jobId, bytes32 resultHash, bytes32 resultBlobId, uint32 resultSize, bool ok)
        external
    {
        Job storage j = _recipientJob(jobId);
        if (j.state != JobState.Accepted) revert JobNotAccepted();
        if (resultHash == bytes32(0)) revert ZeroResultHash();
        j.state = JobState.Completed;
        j.resultHash = resultHash;
        emit JobCompleted(jobId, j.from, msg.sender, resultHash, resultBlobId, resultSize, ok);
    }

    // ── Emergency stop ──────────────────────────────────────────────────────

    /// @notice Block new commitments (owner only). Closing paths stay open.
    function pause() external onlyOwner {
        _pause();
    }

    /// @notice Re-allow new commitments (owner only).
    function unpause() external onlyOwner {
        _unpause();
    }

    /// @notice Always reverts: renouncing would leave the contract unable to unpause.
    function renounceOwnership() public pure override {
        revert RenounceDisabled();
    }

    // ── Internal ────────────────────────────────────────────────────────────

    function _activate(Link storage l, address from, address to, bytes32 expectedScopeHash) private {
        bytes32 pendingHash = l.pendingScopeHash;
        if (expectedScopeHash != pendingHash) revert ScopeMismatch(expectedScopeHash, pendingHash);
        _requireActive(from, to);

        uint32 version = l.version + 1;
        l.state = LinkState.Active;
        l.pending = Pending.None;
        l.version = version;
        l.agreedScopeHash = pendingHash;
        l.pendingScopeHash = bytes32(0);
        emit LinkActivated(from, to, pendingHash, version);
    }

    function _recipientJob(uint256 jobId) private view returns (Job storage j) {
        j = jobs[jobId];
        if (j.to != msg.sender) revert NotJobRecipient();
    }

    function _requireActive(address a, address b) private view {
        if (!registry.isActive(a)) revert NodeInactive(a);
        if (!registry.isActive(b)) revert NodeInactive(b);
    }
}
