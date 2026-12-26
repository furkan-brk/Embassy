// SPDX-License-Identifier: LicenseRef-PolyForm-Strict-1.0.0
pragma solidity 0.8.24;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/access/Ownable2Step.sol";
import "@openzeppelin/contracts/utils/Pausable.sol";
import "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import "./IEmbassyRegistry.sol";

/**
 * @title  EmbassyAgreements (v1)
 * @notice Report agreements between two Agent Tale nodes, the anchor of every delivered
 *         report, its receipt / dispute, and each node's audit-log head
 *         (docs/mimari/embassy/adr/ADR-K02 §2.2, plan §5). Only hashes touch the chain.
 *
 * Who calls what:
 *  - Every transaction is sent by a node (operator) wallet. Agreement decisions and the
 *    report approval also carry an EIP-712 signature (domain "EmbassyAgreements" / "1")
 *    of one of that node's officers; `registry.isOfficer(node, signer)` decides.
 *  - Order of checks for signed calls (ADR-K02 §2.2): node active → right party →
 *    deadline → ECDSA recover (malleable s rejected) → officer → state.
 *  - `confirmReceipt` / `disputeReport` / `anchorAuditHead` carry no officer signature:
 *    the requester node confirms automatically, a hash mismatch is objective evidence.
 *
 * Rules:
 *  - K-04: a report can only be anchored while the agreement is Active and
 *    block.timestamp < validUntil. No grace period.
 *  - K-05: the run counter on chain is the number of CONFIRMED receipts; the agreement
 *    becomes Fulfilled when it reaches maxRuns.
 *  - K-11: the reportId is part of the signed ReportApproval message.
 *  - Mutual cancellation of an Active agreement: both parties call requestCancellation
 *    within CANCEL_WINDOW (14 days) of each other.
 *  - Replay: every signature is bound to agreementId (+ reportId) and a deadline, and the
 *    state machine never repeats a transition, so no nonce is needed. chainId and the
 *    contract address in the domain stop cross-chain / cross-deployment replay.
 *  - `pause()` only blocks calls that create commitments (propose, accept, anchor).
 *    Reject, cancel, receipts, disputes and audit heads stay open.
 *  - Officers are EOAs (EIP-1271 contract wallets are out of PoC scope).
 *  - No value transfer, only view calls into the immutable registry. No proxy.
 */
contract EmbassyAgreements is EIP712, Ownable2Step, Pausable {
    enum Status { None, Proposed, Active, Rejected, Cancelled, Fulfilled }
    enum AnchorState { None, Anchored, Confirmed, Disputed }

    /// @notice AgreementDecision.decision values.
    uint8 public constant DECISION_ACCEPT = 1;
    uint8 public constant DECISION_REJECT = 2;
    uint8 public constant DECISION_CANCEL = 3;
    uint8 public constant DECISION_REQUEST_CANCELLATION = 4;

    /// @notice Both cancellation requests must fall within this window.
    uint64 public constant CANCEL_WINDOW = 14 days;

    bytes32 public constant PROPOSE_AGREEMENT_TYPEHASH = keccak256(
        "ProposeAgreement(bytes32 agreementId,address requester,address provider,bytes32 templateHash,bytes32 termsHash,uint64 validUntil,uint32 maxRuns,uint256 deadline)"
    );
    bytes32 public constant AGREEMENT_DECISION_TYPEHASH =
        keccak256("AgreementDecision(bytes32 agreementId,bytes32 termsHash,uint8 decision,uint256 deadline)");
    bytes32 public constant REPORT_APPROVAL_TYPEHASH =
        keccak256("ReportApproval(bytes32 agreementId,bytes32 reportId,bytes32 contentHash,uint256 deadline)");
    bytes32 public constant MANUAL_DISPUTE_TYPEHASH =
        keccak256("ManualDispute(bytes32 agreementId,bytes32 reportId,bytes32 reasonHash,uint256 deadline)");

    struct Agreement {
        address requester;          // requester + validUntil + maxRuns share one slot
        uint64  validUntil;
        uint32  maxRuns;
        address provider;           // provider + confirmed + status share one slot
        uint32  confirmed;
        Status  status;
        bytes32 templateHash;
        bytes32 termsHash;
        uint64  cancelRequestedByRequester; // timestamps; 0 = none
        uint64  cancelRequestedByProvider;
    }

    struct Anchor {
        bytes32     contentHash;
        address     officer;    // officer + anchoredAt + state share one slot
        uint64      anchoredAt;
        AnchorState state;
    }

    /// @notice Registry the node / officer checks read (immutable).
    IEmbassyRegistry public immutable registry;

    mapping(bytes32 => Agreement) public agreements;
    mapping(bytes32 => mapping(bytes32 => Anchor)) public anchors;
    mapping(bytes32 => mapping(bytes32 => bytes32)) public manualDisputes;
    event ReportManuallyDisputed(bytes32 indexed agreementId, bytes32 indexed reportId, address indexed requester,
        address officer, bytes32 reasonHash);
    error ManualDisputeExists();
    error ReceiptNotConfirmed();
    /// @notice node => last anchored audit-log index / head hash.
    mapping(address => uint64) public lastAuditIndex;
    mapping(address => bytes32) public lastAuditHead;

    event AgreementProposed(
        bytes32 indexed agreementId,
        address indexed requester,
        address indexed provider,
        bytes32 templateHash,
        bytes32 termsHash,
        uint64 validUntil,
        uint32 maxRuns,
        address officer
    );
    event AgreementAccepted(bytes32 indexed agreementId, address indexed provider, address officer);
    event AgreementRejected(bytes32 indexed agreementId, address indexed provider, address officer, bytes32 reasonHash);
    event AgreementCancelled(bytes32 indexed agreementId, address indexed by, address officer);
    event CancellationRequested(bytes32 indexed agreementId, address indexed by, address officer);
    event AgreementFulfilled(bytes32 indexed agreementId, uint32 confirmed);
    event ReportAnchored(
        bytes32 indexed agreementId,
        bytes32 indexed reportId,
        address indexed provider,
        bytes32 contentHash,
        address officer
    );
    event ReceiptConfirmed(bytes32 indexed agreementId, bytes32 indexed reportId, address indexed requester, uint32 confirmed);
    event ReportDisputed(bytes32 indexed agreementId, bytes32 indexed reportId, address indexed requester, bytes32 computedHash);
    event AuditHeadAnchored(address indexed node, uint64 index, bytes32 headHash);

    error NodeInactive(address node);
    error ZeroAgreementId();
    error AgreementExists();
    error SelfAgreement();
    error ZeroHash();
    error InvalidValidity();
    error ZeroMaxRuns();
    error WrongParty();
    error SignatureExpired();
    error InvalidSignature();
    error NotOfficer(address signer);
    error InvalidState();
    error AgreementNotActive();
    error ReportExists();
    error ReportNotAnchored();
    error HashMatches();
    error CancellationPending();
    error InvalidAuditIndex();
    error NotAContract(address account);
    error RenounceDisabled();

    /// @param registry_     EmbassyRegistry v2 (must be a contract).
    /// @param initialOwner  Owner allowed to pause/unpause (two-step transferable).
    constructor(IEmbassyRegistry registry_, address initialOwner)
        EIP712("EmbassyAgreements", "1")
        Ownable(initialOwner)
    {
        if (address(registry_).code.length == 0) revert NotAContract(address(registry_));
        registry = registry_;
    }

    // ── Agreement lifecycle ─────────────────────────────────────────────────

    /**
     * @notice Requester node proposes an agreement; signed by a requester officer over
     *         ProposeAgreement(agreementId, requester, provider, templateHash, termsHash,
     *         validUntil, maxRuns, deadline).
     */
    function proposeAgreement(
        bytes32 agreementId,
        address provider,
        bytes32 templateHash,
        bytes32 termsHash,
        uint64 validUntil,
        uint32 maxRuns,
        uint256 deadline,
        bytes calldata officerSig
    ) external whenNotPaused {
        _requireActive(msg.sender);
        if (agreementId == bytes32(0)) revert ZeroAgreementId();
        Agreement storage a = agreements[agreementId];
        if (a.status != Status.None) revert AgreementExists();
        if (provider == msg.sender) revert SelfAgreement();
        _requireActive(provider);
        if (templateHash == bytes32(0) || termsHash == bytes32(0)) revert ZeroHash();
        if (validUntil <= block.timestamp) revert InvalidValidity();
        if (maxRuns == 0) revert ZeroMaxRuns();

        bytes32 structHash = keccak256(
            abi.encode(
                PROPOSE_AGREEMENT_TYPEHASH,
                agreementId,
                msg.sender,
                provider,
                templateHash,
                termsHash,
                validUntil,
                maxRuns,
                deadline
            )
        );
        address officer = _requireOfficer(msg.sender, structHash, deadline, officerSig);

        a.requester = msg.sender;
        a.provider = provider;
        a.templateHash = templateHash;
        a.termsHash = termsHash;
        a.validUntil = validUntil;
        a.maxRuns = maxRuns;
        a.status = Status.Proposed;

        emit AgreementProposed(agreementId, msg.sender, provider, templateHash, termsHash, validUntil, maxRuns, officer);
    }

    /// @notice Provider accepts a Proposed, unexpired agreement (decision 1).
    function acceptAgreement(bytes32 agreementId, uint256 deadline, bytes calldata officerSig) external whenNotPaused {
        Agreement storage a = agreements[agreementId];
        address officer = _decide(a, agreementId, a.provider, DECISION_ACCEPT, deadline, officerSig);
        if (a.status != Status.Proposed) revert InvalidState();
        if (block.timestamp >= a.validUntil) revert AgreementNotActive();
        a.status = Status.Active;
        emit AgreementAccepted(agreementId, msg.sender, officer);
    }

    /// @notice Provider rejects a Proposed agreement (decision 2). reasonHash is informational
    ///         and not part of the signed message.
    function rejectAgreement(bytes32 agreementId, bytes32 reasonHash, uint256 deadline, bytes calldata officerSig)
        external
    {
        Agreement storage a = agreements[agreementId];
        address officer = _decide(a, agreementId, a.provider, DECISION_REJECT, deadline, officerSig);
        if (a.status != Status.Proposed) revert InvalidState();
        a.status = Status.Rejected;
        emit AgreementRejected(agreementId, msg.sender, officer, reasonHash);
    }

    /// @notice Requester withdraws a Proposed agreement (decision 3).
    function cancelAgreement(bytes32 agreementId, uint256 deadline, bytes calldata officerSig) external {
        Agreement storage a = agreements[agreementId];
        address officer = _decide(a, agreementId, a.requester, DECISION_CANCEL, deadline, officerSig);
        if (a.status != Status.Proposed) revert InvalidState();
        a.status = Status.Cancelled;
        emit AgreementCancelled(agreementId, msg.sender, officer);
    }

    /**
     * @notice Either party asks to end an Active agreement (decision 4). When the other
     *         party asked within CANCEL_WINDOW, the agreement is Cancelled.
     */
    function requestCancellation(bytes32 agreementId, uint256 deadline, bytes calldata officerSig) external {
        Agreement storage a = agreements[agreementId];
        bool isRequester = msg.sender == a.requester && msg.sender != address(0);
        address party = isRequester ? a.requester : a.provider;
        address officer = _decide(a, agreementId, party, DECISION_REQUEST_CANCELLATION, deadline, officerSig);
        if (a.status != Status.Active) revert InvalidState();

        uint64 nowTs = uint64(block.timestamp);
        uint64 mine = isRequester ? a.cancelRequestedByRequester : a.cancelRequestedByProvider;
        uint64 theirs = isRequester ? a.cancelRequestedByProvider : a.cancelRequestedByRequester;
        if (mine != 0 && nowTs - mine <= CANCEL_WINDOW) revert CancellationPending();
        if (isRequester) a.cancelRequestedByRequester = nowTs;
        else a.cancelRequestedByProvider = nowTs;
        emit CancellationRequested(agreementId, msg.sender, officer);

        if (theirs != 0 && nowTs - theirs <= CANCEL_WINDOW) {
            a.status = Status.Cancelled;
            emit AgreementCancelled(agreementId, msg.sender, officer);
        }
    }

    // ── Reports ─────────────────────────────────────────────────────────────

    /**
     * @notice Provider anchors an approved report. The provider officer's approval is
     *         verified here: ReportApproval(agreementId, reportId, contentHash, deadline).
     *         K-04: only while isActive(agreementId) — no grace after validUntil.
     */
    function anchorReport(
        bytes32 agreementId,
        bytes32 reportId,
        bytes32 contentHash,
        uint256 deadline,
        bytes calldata approvalSig
    ) external whenNotPaused {
        Agreement storage a = agreements[agreementId];
        _requireActive(msg.sender);
        if (msg.sender != a.provider) revert WrongParty();
        if (reportId == bytes32(0) || contentHash == bytes32(0)) revert ZeroHash();
        bytes32 structHash = keccak256(abi.encode(REPORT_APPROVAL_TYPEHASH, agreementId, reportId, contentHash, deadline));
        address officer = _requireOfficer(msg.sender, structHash, deadline, approvalSig);
        if (!_isActive(a)) revert AgreementNotActive();
        Anchor storage an = anchors[agreementId][reportId];
        if (an.state != AnchorState.None) revert ReportExists();

        an.contentHash = contentHash;
        an.officer = officer;
        an.anchoredAt = uint64(block.timestamp);
        an.state = AnchorState.Anchored;
        emit ReportAnchored(agreementId, reportId, msg.sender, contentHash, officer);
    }

    /**
     * @notice Requester node confirms an anchored report whose recomputed hash matched
     *         (K-05: this is the run counter). Allowed after validUntil for reports anchored
     *         in time; the agreement becomes Fulfilled at maxRuns.
     */
    function confirmReceipt(bytes32 agreementId, bytes32 reportId) external {
        Agreement storage a = agreements[agreementId];
        _requireActive(msg.sender);
        if (msg.sender != a.requester) revert WrongParty();
        if (a.status != Status.Active) revert AgreementNotActive();
        Anchor storage an = anchors[agreementId][reportId];
        if (an.state != AnchorState.Anchored) revert ReportNotAnchored();

        an.state = AnchorState.Confirmed;
        uint32 confirmed = a.confirmed + 1;
        a.confirmed = confirmed;
        emit ReceiptConfirmed(agreementId, reportId, msg.sender, confirmed);
        if (confirmed >= a.maxRuns) {
            a.status = Status.Fulfilled;
            emit AgreementFulfilled(agreementId, confirmed);
        }
    }

    /// @notice Requester node disputes an anchored report whose recomputed hash differs.
    function disputeReport(bytes32 agreementId, bytes32 reportId, bytes32 computedHash) external {
        Agreement storage a = agreements[agreementId];
        _requireActive(msg.sender);
        if (msg.sender != a.requester) revert WrongParty();
        Anchor storage an = anchors[agreementId][reportId];
        if (an.state != AnchorState.Anchored) revert ReportNotAnchored();
        if (computedHash == an.contentHash) revert HashMatches();
        an.state = AnchorState.Disputed;
        emit ReportDisputed(agreementId, reportId, msg.sender, computedHash);
    }

    /// @notice An Officer can contest a confirmed report without altering its receipt or the run counter.
    function manuallyDisputeReport(bytes32 agreementId, bytes32 reportId, bytes32 reasonHash,
        uint256 deadline, bytes calldata officerSig) external {
        _requireActive(msg.sender);
        if (msg.sender != agreements[agreementId].requester) revert WrongParty();
        if (anchors[agreementId][reportId].state != AnchorState.Confirmed) revert ReceiptNotConfirmed();
        if (reasonHash == bytes32(0)) revert ZeroHash();
        if (manualDisputes[agreementId][reportId] != bytes32(0)) revert ManualDisputeExists();
        bytes32 structHash = keccak256(abi.encode(MANUAL_DISPUTE_TYPEHASH, agreementId, reportId, reasonHash, deadline));
        address officer = _requireOfficer(msg.sender, structHash, deadline, officerSig);
        manualDisputes[agreementId][reportId] = reasonHash;
        emit ReportManuallyDisputed(agreementId, reportId, msg.sender, officer, reasonHash);
    }

    // ── Audit head ──────────────────────────────────────────────────────────

    /// @notice Node anchors the head of its hash-chained audit log; index strictly increases.
    function anchorAuditHead(uint64 index, bytes32 headHash) external {
        _requireActive(msg.sender);
        if (headHash == bytes32(0)) revert ZeroHash();
        if (index <= lastAuditIndex[msg.sender]) revert InvalidAuditIndex();
        lastAuditIndex[msg.sender] = index;
        lastAuditHead[msg.sender] = headHash;
        emit AuditHeadAnchored(msg.sender, index, headHash);
    }

    // ── Views ───────────────────────────────────────────────────────────────

    /// @notice Active and not past validUntil.
    function isActive(bytes32 agreementId) external view returns (bool) {
        return _isActive(agreements[agreementId]);
    }

    /// @notice EIP-712 domain separator (name "EmbassyAgreements", version "1").
    function domainSeparator() external view returns (bytes32) {
        return _domainSeparatorV4();
    }

    // ── Emergency stop ──────────────────────────────────────────────────────

    function pause() external onlyOwner {
        _pause();
    }

    function unpause() external onlyOwner {
        _unpause();
    }

    /// @notice Always reverts: renouncing would leave the contract unable to unpause.
    function renounceOwnership() public pure override {
        revert RenounceDisabled();
    }

    // ── Internal ────────────────────────────────────────────────────────────

    function _isActive(Agreement storage a) private view returns (bool) {
        return a.status == Status.Active && block.timestamp < a.validUntil;
    }

    function _requireActive(address node) private view {
        if (!registry.isActive(node)) revert NodeInactive(node);
    }

    /// @dev Steps 1–5 of the ADR-K02 check order for an AgreementDecision. `party` is the
    ///      address the caller must be (0 for an unknown agreement, so it never matches).
    function _decide(
        Agreement storage a,
        bytes32 agreementId,
        address party,
        uint8 decision,
        uint256 deadline,
        bytes calldata sig
    ) private view returns (address) {
        _requireActive(msg.sender);
        if (party == address(0) || msg.sender != party) revert WrongParty();
        bytes32 structHash =
            keccak256(abi.encode(AGREEMENT_DECISION_TYPEHASH, agreementId, a.termsHash, decision, deadline));
        return _requireOfficer(msg.sender, structHash, deadline, sig);
    }

    /// @dev Deadline → recover (malformed / high-s → InvalidSignature) → isOfficer(node, signer).
    function _requireOfficer(address node, bytes32 structHash, uint256 deadline, bytes calldata sig)
        private
        view
        returns (address signer)
    {
        if (block.timestamp > deadline) revert SignatureExpired();
        ECDSA.RecoverError err;
        (signer, err, ) = ECDSA.tryRecover(_hashTypedDataV4(structHash), sig);
        if (err != ECDSA.RecoverError.NoError) revert InvalidSignature();
        if (!registry.isOfficer(node, signer)) revert NotOfficer(signer);
    }
}
