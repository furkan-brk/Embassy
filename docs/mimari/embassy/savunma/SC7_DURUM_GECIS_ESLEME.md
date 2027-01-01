# SC-7 Akıllı Sözleşme Durum Geçişi → Test Eşleme Tablosu

- **Git revizyonu:** `fc491a275c801e51eaca141a8c7d9fc44f01a700` (+ yerel P0/P1 değişiklikleri; Solidity kontratları değişmedi — FR-D4)
- **Komut:** `cd contracts && npx hardhat test`
- **Ham günlük:** [hardhat_test.log](../savunma-kayitlari/hardhat_test.log)
- **Toplam geçen test:** **204 / 204 (0 hata)**

## Paket Bazında Dağılım

| Paket / Test Grubu | Test Sayısı | Hata |
|---|---:|---:|
| Canonical form vectors (RFC 8785 + plan §7) | [{'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'jcs: rfc8785 section 3.2.2 example'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'jcs: rfc8785 section 3.2.3 member sorting (UTF-16 code units)'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'jcs: nested objects sort, arrays keep order, whitespace dropped'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'jcs: control characters and solidus'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'jcs: empty containers'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'numbers use the ECMAScript format'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'sha256: template definition'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'sha256: report'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'sha256: sorted tool list'}, {'suite': 'Canonical form vectors (RFC 8785 + plan §7)', 'group': '', 'test': 'audit entry hash chain'}] | 0 |
| EIP-712 vectors (contracts/test/vectors/eip712.json) | [{'suite': 'EIP-712 vectors (contracts/test/vectors/eip712.json)', 'group': '', 'test': 'the committed file matches what ethers produces'}, {'suite': 'EIP-712 vectors (contracts/test/vectors/eip712.json)', 'group': '', 'test': 'every signature recovers to its signer'}, {'suite': 'EIP-712 vectors (contracts/test/vectors/eip712.json)', 'group': '', 'test': 'the contracts hash the same struct for the same message'}] | 0 |
| EmbassyAgreements | [{'suite': 'EmbassyAgreements', 'group': 'deployment', 'test': 'needs a registry contract'}, {'suite': 'EmbassyAgreements', 'group': 'deployment', 'test': 'domain is EmbassyAgreements / 1 and type hashes match the ADR'}, {'suite': 'EmbassyAgreements', 'group': 'deployment', 'test': 'renounceOwnership is disabled and pause/unpause are owner-only'}, {'suite': 'EmbassyAgreements', 'group': 'proposeAgreement', 'test': 'stores the agreement and names the signing officer'}, {'suite': 'EmbassyAgreements', 'group': 'proposeAgreement', 'test': 'rejects bad inputs'}, {'suite': 'EmbassyAgreements', 'group': 'proposeAgreement', 'test': 'only an active node, signed by one of ITS officers'}, {'suite': 'EmbassyAgreements', 'group': 'proposeAgreement', 'test': 'the signature covers every field and has a deadline'}, {'suite': 'EmbassyAgreements', 'group': 'proposeAgreement', 'test': 'is blocked while paused'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'provider officer accepts → Active'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'only the provider, only its officer, only the signed decision'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'cannot accept after validUntil'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'cannot accept while paused, but can reject'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'requester withdraws a Proposed agreement, not an Active one'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'reject only works on a Proposed agreement'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'cancel of an Active agreement needs requestCancellation'}, {'suite': 'EmbassyAgreements', 'group': 'accept / reject / cancel', 'test': 'a frozen provider can no longer accept'}, {'suite': 'EmbassyAgreements', 'group': 'requestCancellation (14-day mutual)', 'test': 'both sides within 14 days → Cancelled'}, {'suite': 'EmbassyAgreements', 'group': 'requestCancellation (14-day mutual)', 'test': 'a request older than 14 days does not count'}, {'suite': 'EmbassyAgreements', 'group': 'requestCancellation (14-day mutual)', 'test': 'strangers and wrong officers are refused'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'anchorReport stores the anchor and the approving officer'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': "approval is bound to reportId and contentHash (K-11) and to the provider's officer"}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'K-04: no anchor at or after validUntil, no anchor on a Proposed agreement'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'no anchor on a Proposed agreement or while paused'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'K-05: confirmed receipts count runs; maxRuns → Fulfilled'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'no receipt once the agreement is no longer Active (cancelled)'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'a report anchored in time can be confirmed after validUntil'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'disputeReport needs a different hash; a disputed report cannot be confirmed'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'records a signed manual dispute without changing a fulfilled agreement or its confirmed count'}, {'suite': 'EmbassyAgreements', 'group': 'reports', 'test': 'receipts and disputes stay open while paused'}, {'suite': 'EmbassyAgreements', 'group': 'anchorAuditHead', 'test': 'index strictly increases per node'}, {'suite': 'EmbassyAgreements', 'group': 'anchorAuditHead', 'test': 'rejects a zero head and inactive nodes'}] | 0 |
| EmbassyJobs — jobs | [{'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'creates an Open job with a sender-nonce jobId and emits JobCreated'}, {'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'records the link version in force (after a grant change)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'nonces are per sender'}, {'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'rejects self jobs, zero payload hash and zero size'}, {'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'requires an Active link (none / reverse / zero address / revoked / pending-only)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'rejects deregistered sender or recipient'}, {'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'rejects a stale (or future) recipient key version'}, {'suite': 'EmbassyJobs — jobs', 'group': 'createJob', 'test': 'is blocked while paused'}, {'suite': 'EmbassyJobs — jobs', 'group': 'acceptJob', 'test': 'recipient accepts an Open job'}, {'suite': 'EmbassyJobs — jobs', 'group': 'acceptJob', 'test': 'only the recipient (unknown ids too)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'acceptJob', 'test': 'requires Open'}, {'suite': 'EmbassyJobs — jobs', 'group': 'acceptJob', 'test': 'requires the link still Active'}, {'suite': 'EmbassyJobs — jobs', 'group': 'acceptJob', 'test': 'requires both nodes still registered'}, {'suite': 'EmbassyJobs — jobs', 'group': 'acceptJob', 'test': 'still accepts a job encrypted to a key version that has since rotated'}, {'suite': 'EmbassyJobs — jobs', 'group': 'acceptJob', 'test': 'is blocked while paused'}, {'suite': 'EmbassyJobs — jobs', 'group': 'rejectJob', 'test': 'recipient rejects an Open job with a reason code'}, {'suite': 'EmbassyJobs — jobs', 'group': 'rejectJob', 'test': 'only the recipient, only Open'}, {'suite': 'EmbassyJobs — jobs', 'group': 'rejectJob', 'test': 'a deregistered recipient can still reject (emergency key revocation, reason 6)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'cancelJob', 'test': 'sender cancels an Open job'}, {'suite': 'EmbassyJobs — jobs', 'group': 'cancelJob', 'test': 'only the sender'}, {'suite': 'EmbassyJobs — jobs', 'group': 'cancelJob', 'test': 'cannot cancel a rejected job'}, {'suite': 'EmbassyJobs — jobs', 'group': 'accept ↔ cancel race (ADR §5.3)', 'test': 'accept first: cancel reverts JobNotOpen, job stays Accepted'}, {'suite': 'EmbassyJobs — jobs', 'group': 'accept ↔ cancel race (ADR §5.3)', 'test': 'cancel first: accept reverts JobNotOpen, job stays Cancelled'}, {'suite': 'EmbassyJobs — jobs', 'group': 'accept ↔ cancel race (ADR §5.3)', 'test': 'both in one block: exactly one wins, in tx order'}, {'suite': 'EmbassyJobs — jobs', 'group': 'completeJob', 'test': 'recipient completes an Accepted job'}, {'suite': 'EmbassyJobs — jobs', 'group': 'completeJob', 'test': 'emits ok=false for a failed tool call'}, {'suite': 'EmbassyJobs — jobs', 'group': 'completeJob', 'test': 'requires recipient, Accepted and a non-zero result hash'}, {'suite': 'EmbassyJobs — jobs', 'group': 'revoke / deregister with jobs in flight', 'test': 'after revoke an Open job can still be rejected or cancelled, not accepted'}, {'suite': 'EmbassyJobs — jobs', 'group': 'revoke / deregister with jobs in flight', 'test': 'revoke → re-propose → accept does not revive a job created before the revoke'}, {'suite': 'EmbassyJobs — jobs', 'group': 'revoke / deregister with jobs in flight', 'test': 'a grant change (no revoke) does not invalidate earlier Open jobs'}, {'suite': 'EmbassyJobs — jobs', 'group': 'revoke / deregister with jobs in flight', 'test': 'after revoke an Accepted job can still be completed'}, {'suite': 'EmbassyJobs — jobs', 'group': 'revoke / deregister with jobs in flight', 'test': 'deregister → re-register → accept an old job: accepted (documented behaviour)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'revoke / deregister with jobs in flight', 'test': 'after the sender deregisters, its Open job can be cancelled / rejected and its Accepted job completed'}, {'suite': 'EmbassyJobs — jobs', 'group': 'freezeNode', 'test': 'createJob reverts NodeInactive when sender A is frozen'}, {'suite': 'EmbassyJobs — jobs', 'group': 'freezeNode', 'test': 'createJob reverts NodeInactive when recipient B is frozen'}, {'suite': 'EmbassyJobs — jobs', 'group': 'freezeNode', 'test': 'acceptJob reverts NodeInactive when sender A is frozen'}, {'suite': 'EmbassyJobs — jobs', 'group': 'freezeNode', 'test': 'acceptJob reverts NodeInactive when recipient B is frozen'}, {'suite': 'EmbassyJobs — jobs', 'group': 'freezeNode', 'test': 'open jobs can be rejected/cancelled and Accepted jobs completed when sender A is frozen'}, {'suite': 'EmbassyJobs — jobs', 'group': 'freezeNode', 'test': 'open jobs can be rejected/cancelled and Accepted jobs completed when recipient B is frozen'}, {'suite': 'EmbassyJobs — jobs', 'group': 'pause keeps closing paths open (ADR K8)', 'test': 'reject / cancel / complete / revoke / setGrant work while paused; create / accept do not'}, {'suite': 'EmbassyJobs — jobs', 'group': 'invariants (seeded PRNG)', 'test': 'job state monotonic, terminal states absorbing, link version non-decreasing (seed 1)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'invariants (seeded PRNG)', 'test': 'job state monotonic, terminal states absorbing, link version non-decreasing (seed 12648430)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'invariants (seeded PRNG)', 'test': 'job state monotonic, terminal states absorbing, link version non-decreasing (seed 20261011)'}, {'suite': 'EmbassyJobs — jobs', 'group': 'test vectors', 'test': 'matches contracts/test/vectors/embassy-vectors.json'}, {'suite': 'EmbassyJobs — jobs', 'group': 'test vectors', 'test': 'JCS canonical form is the exact expected byte string'}, {'suite': 'EmbassyJobs — jobs', 'group': 'test vectors', 'test': 'the on-chain derivation equals the off-chain formula'}] | 0 |
| EmbassyJobs — links | [{'suite': 'EmbassyJobs — links', 'group': 'deployment', 'test': 'stores the immutable registry and owner'}, {'suite': 'EmbassyJobs — links', 'group': 'deployment', 'test': 'rejects a zero registry'}, {'suite': 'EmbassyJobs — links', 'group': 'deployment', 'test': 'rejects a registry address without code (EOA) with NotAContract'}, {'suite': 'EmbassyJobs — links', 'group': 'deployment', 'test': 'rejects a zero owner'}, {'suite': 'EmbassyJobs — links', 'group': 'deployment', 'test': 'only the owner can pause/unpause'}, {'suite': 'EmbassyJobs — links', 'group': 'renounceOwnership', 'test': 'always reverts RenounceDisabled (owner, stranger, while paused)'}, {'suite': 'EmbassyJobs — links', 'group': 'renounceOwnership', 'test': 'a two-step ownership transfer still works and the new owner can pause/unpause'}, {'suite': 'EmbassyJobs — links', 'group': 'registry pause is independent', 'test': 'pausing the registry does not block link negotiation, jobs or closing paths'}, {'suite': 'EmbassyJobs — links', 'group': 'proposeLink', 'test': 'sets (·, Proposed) and emits'}, {'suite': 'EmbassyJobs — links', 'group': 'proposeLink', 'test': 'rejects zero address, self link and zero scope'}, {'suite': 'EmbassyJobs — links', 'group': 'proposeLink', 'test': 'requires both nodes to be active'}, {'suite': 'EmbassyJobs — links', 'group': 'proposeLink', 'test': 'overwrites a previous proposal and a counter'}, {'suite': 'EmbassyJobs — links', 'group': 'proposeLink', 'test': 'is blocked while paused'}, {'suite': 'EmbassyJobs — links', 'group': 'proposeLink', 'test': 'links are directional'}, {'suite': 'EmbassyJobs — links', 'group': 'acceptLink', 'test': 'activates with version 1'}, {'suite': 'EmbassyJobs — links', 'group': 'acceptLink', 'test': 'reverts with ScopeMismatch on the wrong expected hash'}, {'suite': 'EmbassyJobs — links', 'group': 'acceptLink', 'test': 'requires a Proposed pending (not None, not Countered)'}, {'suite': 'EmbassyJobs — links', 'group': 'acceptLink', 'test': 'only the recipient can accept (A cannot accept its own proposal)'}, {'suite': 'EmbassyJobs — links', 'group': 'acceptLink', 'test': 'requires both nodes still active'}, {'suite': 'EmbassyJobs — links', 'group': 'acceptLink', 'test': 'is blocked while paused'}, {'suite': 'EmbassyJobs — links', 'group': 'acceptLink', 'test': "front-run: A swaps the proposal before B's accept lands → ScopeMismatch"}, {'suite': 'EmbassyJobs — links', 'group': 'counterLink / acceptCounter', 'test': 'B counters, A accepts the counter'}, {'suite': 'EmbassyJobs — links', 'group': 'counterLink / acceptCounter', 'test': 'counterLink requires Proposed, non-zero scope, active nodes, not paused'}, {'suite': 'EmbassyJobs — links', 'group': 'counterLink / acceptCounter', 'test': 'B cannot counter its own counter'}, {'suite': 'EmbassyJobs — links', 'group': 'counterLink / acceptCounter', 'test': 'acceptCounter requires Countered'}, {'suite': 'EmbassyJobs — links', 'group': 'counterLink / acceptCounter', 'test': 'acceptCounter enforces ScopeMismatch, active nodes and pause'}, {'suite': 'EmbassyJobs — links', 'group': 'counterLink / acceptCounter', 'test': "A re-proposing invalidates B's counter (acceptCounter → NotCountered)"}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'B rejects a Proposed; non-parties may not'}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'A withdraws its own Proposed'}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'A rejects a Countered; non-parties may not'}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'B withdraws its own Countered'}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'withdrawing a stale proposal / counter on an Active link keeps the agreement'}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'reverts with nothing pending'}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'keeps an Active agreement in force when a renegotiation is rejected'}, {'suite': 'EmbassyJobs — links', 'group': 'rejectLink', 'test': 'stays available while paused'}, {'suite': 'EmbassyJobs — links', 'group': 'renegotiation', 'test': "keeps B's grant across a renegotiation (grant is not cleared on activation)"}, {'suite': 'EmbassyJobs — links', 'group': 'renegotiation', 'test': 'accepting a new proposal on an Active link bumps the version'}, {'suite': 'EmbassyJobs — links', 'group': 'setGrant', 'test': 'requires an Active link and only acts on links[from][msg.sender]'}, {'suite': 'EmbassyJobs — links', 'group': 'setGrant', 'test': 'sets and clears the grant, bumping the version each time'}, {'suite': 'EmbassyJobs — links', 'group': 'setGrant', 'test': 'stays available while paused'}, {'suite': 'EmbassyJobs — links', 'group': 'setGrant', 'test': 'reverts on a revoked link'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'A revokes an Active link: (Revoked, None), grant cleared, version++'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'B can revoke too'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'revoking a pending-only link does not bump the version'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'only parties can revoke'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'reverts with nothing to revoke (None / already Revoked)'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'a revoked link can be re-proposed and re-activated; version continues'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'records revokedAtVersion only when an agreement was in force'}, {'suite': 'EmbassyJobs — links', 'group': 'revokeLink', 'test': 'stays available while paused'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'proposeLink reverts NodeInactive when initiator is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'proposeLink reverts NodeInactive when counterparty is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'acceptLink reverts NodeInactive when proposer is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'acceptLink reverts NodeInactive when recipient is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'counterLink reverts NodeInactive when proposer is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'counterLink reverts NodeInactive when recipient is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'acceptCounter reverts NodeInactive when initiator is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'acceptCounter reverts NodeInactive when counterparty is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'Proposed link can still be closed via rejectLink after initiator is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'Proposed link can still be closed via rejectLink after counterparty is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'Countered link can still be closed via rejectLink after initiator is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'Countered link can still be closed via rejectLink after counterparty is frozen'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'Active link can still have grants cleared and be revoked by the frozen node'}, {'suite': 'EmbassyJobs — links', 'group': 'freezeNode', 'test': 'frozen node can still clear its grant, and the active counterparty can revoke the link'}] | 0 |
| EmbassyRegistry | [{'suite': 'EmbassyRegistry', 'group': 'deployment', 'test': 'sets the initial owner'}, {'suite': 'EmbassyRegistry', 'group': 'deployment', 'test': 'reverts with a zero initial owner'}, {'suite': 'EmbassyRegistry', 'group': 'deployment', 'test': 'transfers ownership in two steps'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'registers a node with keyVersion 1'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'reports unknown nodes as inactive with keyVersion 0'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'reverts when already active'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'reverts on a zero encryption key'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'enforces endpoint length 1..256 bytes'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'enforces display name length 1..64 bytes (bytes, not characters)'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'accepts multibyte UTF-8 display names up to exactly 64 bytes'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'rejects ASCII control bytes (0x00–0x1F, 0x7F) in endpoint and display name'}, {'suite': 'EmbassyRegistry', 'group': 'register', 'test': 'is blocked while paused and allowed again after unpause'}, {'suite': 'EmbassyRegistry', 'group': 'rotateKey', 'test': 'bumps keyVersion and records a normal rotation'}, {'suite': 'EmbassyRegistry', 'group': 'rotateKey', 'test': 'records an emergency rotation'}, {'suite': 'EmbassyRegistry', 'group': 'rotateKey', 'test': 'reverts on a zero key'}, {'suite': 'EmbassyRegistry', 'group': 'rotateKey', 'test': 'reverts for unregistered and deregistered nodes'}, {'suite': 'EmbassyRegistry', 'group': 'rotateKey', 'test': 'stays available while paused'}, {'suite': 'EmbassyRegistry', 'group': 'updateEndpoint / updateDisplayName', 'test': 'updates the endpoint and emits both fields'}, {'suite': 'EmbassyRegistry', 'group': 'updateEndpoint / updateDisplayName', 'test': 'updates the display name and emits both fields'}, {'suite': 'EmbassyRegistry', 'group': 'updateEndpoint / updateDisplayName', 'test': 'rejects control bytes on update'}, {'suite': 'EmbassyRegistry', 'group': 'updateEndpoint / updateDisplayName', 'test': 'validates lengths'}, {'suite': 'EmbassyRegistry', 'group': 'updateEndpoint / updateDisplayName', 'test': 'reverts for inactive nodes'}, {'suite': 'EmbassyRegistry', 'group': 'updateEndpoint / updateDisplayName', 'test': 'stays available while paused'}, {'suite': 'EmbassyRegistry', 'group': 'deregister', 'test': 'deactivates but keeps keyVersion'}, {'suite': 'EmbassyRegistry', 'group': 'deregister', 'test': 'reverts when not active'}, {'suite': 'EmbassyRegistry', 'group': 'deregister', 'test': 'stays available while paused'}, {'suite': 'EmbassyRegistry', 'group': 'deregister', 'test': 'never resets keyVersion across deregister/register'}, {'suite': 'EmbassyRegistry', 'group': 'renounceOwnership', 'test': 'always reverts RenounceDisabled (owner, stranger, while paused)'}, {'suite': 'EmbassyRegistry', 'group': 'renounceOwnership', 'test': 'after a two-step transfer the new owner can pause/unpause but not renounce'}, {'suite': 'EmbassyRegistry', 'group': 'pause access control', 'test': 'only the owner can pause/unpause'}, {'suite': 'EmbassyRegistry', 'group': 'pause access control', 'test': 'the owner has no power over node records'}] | 0 |
| EmbassyRegistry v2 | [{'suite': 'EmbassyRegistry v2', 'group': 'EIP-712 domain', 'test': 'is EmbassyRegistry / 2 on this chain and contract'}, {'suite': 'EmbassyRegistry v2', 'group': 'EIP-712 domain', 'test': 'type hashes match the ADR strings'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'binds the owner, consumes the nonce and emits NodeOwnerBound'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'rejects a zero owner and owner == operator'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'rejects a signature by anyone but the named owner'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'binds the signature to node, key, nonce and contract'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'rejects an expired deadline and accepts deadline == now'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'rejects malformed and high-s signatures'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'a used signature cannot be replayed after deregister'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'keeps the bound owner: re-registration with another owner fails'}, {'suite': 'EmbassyRegistry v2', 'group': 'register with owner signature', 'test': 'the owner wallet cannot edit the node record'}, {'suite': 'EmbassyRegistry v2', 'group': 'setOfficer', 'test': "adds and removes an officer with the owner's signature"}, {'suite': 'EmbassyRegistry v2', 'group': 'setOfficer', 'test': 'the operator alone cannot add an officer'}, {'suite': 'EmbassyRegistry v2', 'group': 'setOfficer', 'test': 'a signature is bound to officer, flag and nonce (no replay)'}, {'suite': 'EmbassyRegistry v2', 'group': 'setOfficer', 'test': 'rejects a zero officer, the operator itself and expired signatures'}, {'suite': 'EmbassyRegistry v2', 'group': 'setOfficer', 'test': 'only an active node can call it'}, {'suite': 'EmbassyRegistry v2', 'group': 'freezeNode', 'test': "anyone relays the owner's signature; the node goes inactive for good"}, {'suite': 'EmbassyRegistry v2', 'group': 'freezeNode', 'test': 'works while paused and after the operator deregistered'}, {'suite': 'EmbassyRegistry v2', 'group': 'freezeNode', 'test': "rejects the operator's own signature, stale nonces, unknown nodes and expiry"}, {'suite': 'EmbassyRegistry v2', 'group': 'freezeNode', 'test': 'EmbassyJobs sees a frozen node as inactive'}] | 0 |
| **Toplam** | **204** | **0** |

## Durum Geçişi → Hardhat Test Grubu Eşlemesi

| Kontrat | Durum Geçişi | İlgili Test Grubu | Test Sayısı | Durum |
|---|---|---|---:|---|
| EmbassyRegistry | unregistered → Active (register) | `register / register with owner signature` | 0 | PASS |
| EmbassyRegistry | Active → keyVersion+1 (rotateKey) | `rotateKey` | 5 | PASS |
| EmbassyRegistry | Active → metadata updated (updateEndpoint / updateDisplayName) | `updateEndpoint / updateDisplayName` | 6 | PASS |
| EmbassyRegistry | Active → Inactive (deregister) | `deregister` | 4 | PASS |
| EmbassyRegistry | Officer added / removed (setOfficer) | `setOfficer` | 5 | PASS |
| EmbassyRegistry | Active/Inactive → Frozen permanently (freezeNode) | `freezeNode` | 4 | PASS |
| EmbassyAgreements | none → Proposed (proposeAgreement) | `proposeAgreement` | 5 | PASS |
| EmbassyAgreements | Proposed → Active (acceptAgreement) | `accept / reject / cancel` | 8 | PASS |
| EmbassyAgreements | Proposed → Rejected (rejectAgreement) | `accept / reject / cancel` | 8 | PASS |
| EmbassyAgreements | Proposed → Cancelled (cancelAgreement) | `accept / reject / cancel` | 8 | PASS |
| EmbassyAgreements | Active → Cancelled (mutual requestCancellation within 14d) | `requestCancellation (14-day mutual)` | 3 | PASS |
| EmbassyAgreements | Active → anchored report (anchorReport) | `reports` | 10 | PASS |
| EmbassyAgreements | anchored → receipt confirmed (+1 run; maxRuns → Fulfilled) | `reports` | 10 | PASS |
| EmbassyAgreements | anchored → disputed (disputeReport; +0 run) | `reports` | 10 | PASS |
| EmbassyAgreements | confirmed → manuallyDisputed (manuallyDisputeReport; preserves prior +1) | `reports` | 10 | PASS |
| EmbassyAgreements | audit head monotonically indexed (anchorAuditHead) | `anchorAuditHead` | 2 | PASS |
| EmbassyJobs (links) | None → Proposed (proposeLink) | `proposeLink` | 6 | PASS |
| EmbassyJobs (links) | Proposed → Active (acceptLink) | `acceptLink` | 7 | PASS |
| EmbassyJobs (links) | Proposed → Countered → Active (counterLink / acceptCounter) | `counterLink / acceptCounter` | 6 | PASS |
| EmbassyJobs (links) | Proposed/Countered → rejected/withdrawn (rejectLink) | `rejectLink` | 8 | PASS |
| EmbassyJobs (links) | Active → version+1 (renegotiation / setGrant) | `renegotiation` | 2 | PASS |
| EmbassyJobs (links) | Active/Pending → Revoked (revokeLink) | `revokeLink` | 8 | PASS |
| EmbassyJobs (jobs) | none → Open (createJob) | `createJob` | 8 | PASS |
| EmbassyJobs (jobs) | Open → Accepted (acceptJob) | `acceptJob` | 7 | PASS |
| EmbassyJobs (jobs) | Open → Rejected (rejectJob) | `rejectJob` | 3 | PASS |
| EmbassyJobs (jobs) | Open → Cancelled (cancelJob) | `cancelJob` | 3 | PASS |
| EmbassyJobs (jobs) | Open: accept ↔ cancel race (exactly one wins) | `accept ↔ cancel race (ADR §5.3)` | 3 | PASS |
| EmbassyJobs (jobs) | Accepted → Completed (completeJob, ok=true/false) | `completeJob` | 3 | PASS |
| EmbassyJobs (jobs) | Invariants (monotonic, absorbing terminal states, 3 seeds) | `invariants (seeded PRNG)` | 3 | PASS |

> **FR-D4 Notu:** `confirmReceipt` (+1 sayaç, `maxRuns` ile `Fulfilled` geçişi), `disputeReport` (0 sayaç artışı) ve `manuallyDisputeReport` (mevcut sayacı ve `Fulfilled` durumunu korur) doğrudan `EmbassyAgreements > reports` grubundaki testlerle doğrulanmıştır. Bu görev kapsamında hiçbir Solidity kontratı, ABI veya dağıtım değiştirilmemiştir.

## Tüm Test İsimleri

### Canonical form vectors (RFC 8785 + plan §7) (10)

- PASS: jcs: rfc8785 section 3.2.2 example
- PASS: jcs: rfc8785 section 3.2.3 member sorting (UTF-16 code units)
- PASS: jcs: nested objects sort, arrays keep order, whitespace dropped
- PASS: jcs: control characters and solidus
- PASS: jcs: empty containers
- PASS: numbers use the ECMAScript format
- PASS: sha256: template definition
- PASS: sha256: report
- PASS: sha256: sorted tool list
- PASS: audit entry hash chain

### EIP-712 vectors (contracts/test/vectors/eip712.json) (3)

- PASS: the committed file matches what ethers produces
- PASS: every signature recovers to its signer
- PASS: the contracts hash the same struct for the same message

### EmbassyAgreements (31)

- PASS: [deployment] needs a registry contract
- PASS: [deployment] domain is EmbassyAgreements / 1 and type hashes match the ADR
- PASS: [deployment] renounceOwnership is disabled and pause/unpause are owner-only
- PASS: [proposeAgreement] stores the agreement and names the signing officer
- PASS: [proposeAgreement] rejects bad inputs
- PASS: [proposeAgreement] only an active node, signed by one of ITS officers
- PASS: [proposeAgreement] the signature covers every field and has a deadline
- PASS: [proposeAgreement] is blocked while paused
- PASS: [accept / reject / cancel] provider officer accepts → Active
- PASS: [accept / reject / cancel] only the provider, only its officer, only the signed decision
- PASS: [accept / reject / cancel] cannot accept after validUntil
- PASS: [accept / reject / cancel] cannot accept while paused, but can reject
- PASS: [accept / reject / cancel] requester withdraws a Proposed agreement, not an Active one
- PASS: [accept / reject / cancel] reject only works on a Proposed agreement
- PASS: [accept / reject / cancel] cancel of an Active agreement needs requestCancellation
- PASS: [accept / reject / cancel] a frozen provider can no longer accept
- PASS: [requestCancellation (14-day mutual)] both sides within 14 days → Cancelled
- PASS: [requestCancellation (14-day mutual)] a request older than 14 days does not count
- PASS: [requestCancellation (14-day mutual)] strangers and wrong officers are refused
- PASS: [reports] anchorReport stores the anchor and the approving officer
- PASS: [reports] approval is bound to reportId and contentHash (K-11) and to the provider's officer
- PASS: [reports] K-04: no anchor at or after validUntil, no anchor on a Proposed agreement
- PASS: [reports] no anchor on a Proposed agreement or while paused
- PASS: [reports] K-05: confirmed receipts count runs; maxRuns → Fulfilled
- PASS: [reports] no receipt once the agreement is no longer Active (cancelled)
- PASS: [reports] a report anchored in time can be confirmed after validUntil
- PASS: [reports] disputeReport needs a different hash; a disputed report cannot be confirmed
- PASS: [reports] records a signed manual dispute without changing a fulfilled agreement or its confirmed count
- PASS: [reports] receipts and disputes stay open while paused
- PASS: [anchorAuditHead] index strictly increases per node
- PASS: [anchorAuditHead] rejects a zero head and inactive nodes

### EmbassyJobs — jobs (46)

- PASS: [createJob] creates an Open job with a sender-nonce jobId and emits JobCreated
- PASS: [createJob] records the link version in force (after a grant change)
- PASS: [createJob] nonces are per sender
- PASS: [createJob] rejects self jobs, zero payload hash and zero size
- PASS: [createJob] requires an Active link (none / reverse / zero address / revoked / pending-only)
- PASS: [createJob] rejects deregistered sender or recipient
- PASS: [createJob] rejects a stale (or future) recipient key version
- PASS: [createJob] is blocked while paused
- PASS: [acceptJob] recipient accepts an Open job
- PASS: [acceptJob] only the recipient (unknown ids too)
- PASS: [acceptJob] requires Open
- PASS: [acceptJob] requires the link still Active
- PASS: [acceptJob] requires both nodes still registered
- PASS: [acceptJob] still accepts a job encrypted to a key version that has since rotated
- PASS: [acceptJob] is blocked while paused
- PASS: [rejectJob] recipient rejects an Open job with a reason code
- PASS: [rejectJob] only the recipient, only Open
- PASS: [rejectJob] a deregistered recipient can still reject (emergency key revocation, reason 6)
- PASS: [cancelJob] sender cancels an Open job
- PASS: [cancelJob] only the sender
- PASS: [cancelJob] cannot cancel a rejected job
- PASS: [accept ↔ cancel race (ADR §5.3)] accept first: cancel reverts JobNotOpen, job stays Accepted
- PASS: [accept ↔ cancel race (ADR §5.3)] cancel first: accept reverts JobNotOpen, job stays Cancelled
- PASS: [accept ↔ cancel race (ADR §5.3)] both in one block: exactly one wins, in tx order
- PASS: [completeJob] recipient completes an Accepted job
- PASS: [completeJob] emits ok=false for a failed tool call
- PASS: [completeJob] requires recipient, Accepted and a non-zero result hash
- PASS: [revoke / deregister with jobs in flight] after revoke an Open job can still be rejected or cancelled, not accepted
- PASS: [revoke / deregister with jobs in flight] revoke → re-propose → accept does not revive a job created before the revoke
- PASS: [revoke / deregister with jobs in flight] a grant change (no revoke) does not invalidate earlier Open jobs
- PASS: [revoke / deregister with jobs in flight] after revoke an Accepted job can still be completed
- PASS: [revoke / deregister with jobs in flight] deregister → re-register → accept an old job: accepted (documented behaviour)
- PASS: [revoke / deregister with jobs in flight] after the sender deregisters, its Open job can be cancelled / rejected and its Accepted job completed
- PASS: [freezeNode] createJob reverts NodeInactive when sender A is frozen
- PASS: [freezeNode] createJob reverts NodeInactive when recipient B is frozen
- PASS: [freezeNode] acceptJob reverts NodeInactive when sender A is frozen
- PASS: [freezeNode] acceptJob reverts NodeInactive when recipient B is frozen
- PASS: [freezeNode] open jobs can be rejected/cancelled and Accepted jobs completed when sender A is frozen
- PASS: [freezeNode] open jobs can be rejected/cancelled and Accepted jobs completed when recipient B is frozen
- PASS: [pause keeps closing paths open (ADR K8)] reject / cancel / complete / revoke / setGrant work while paused; create / accept do not
- PASS: [invariants (seeded PRNG)] job state monotonic, terminal states absorbing, link version non-decreasing (seed 1)
- PASS: [invariants (seeded PRNG)] job state monotonic, terminal states absorbing, link version non-decreasing (seed 12648430)
- PASS: [invariants (seeded PRNG)] job state monotonic, terminal states absorbing, link version non-decreasing (seed 20261011)
- PASS: [test vectors] matches contracts/test/vectors/embassy-vectors.json
- PASS: [test vectors] JCS canonical form is the exact expected byte string
- PASS: [test vectors] the on-chain derivation equals the off-chain formula

### EmbassyJobs — links (63)

- PASS: [deployment] stores the immutable registry and owner
- PASS: [deployment] rejects a zero registry
- PASS: [deployment] rejects a registry address without code (EOA) with NotAContract
- PASS: [deployment] rejects a zero owner
- PASS: [deployment] only the owner can pause/unpause
- PASS: [renounceOwnership] always reverts RenounceDisabled (owner, stranger, while paused)
- PASS: [renounceOwnership] a two-step ownership transfer still works and the new owner can pause/unpause
- PASS: [registry pause is independent] pausing the registry does not block link negotiation, jobs or closing paths
- PASS: [proposeLink] sets (·, Proposed) and emits
- PASS: [proposeLink] rejects zero address, self link and zero scope
- PASS: [proposeLink] requires both nodes to be active
- PASS: [proposeLink] overwrites a previous proposal and a counter
- PASS: [proposeLink] is blocked while paused
- PASS: [proposeLink] links are directional
- PASS: [acceptLink] activates with version 1
- PASS: [acceptLink] reverts with ScopeMismatch on the wrong expected hash
- PASS: [acceptLink] requires a Proposed pending (not None, not Countered)
- PASS: [acceptLink] only the recipient can accept (A cannot accept its own proposal)
- PASS: [acceptLink] requires both nodes still active
- PASS: [acceptLink] is blocked while paused
- PASS: [acceptLink] front-run: A swaps the proposal before B's accept lands → ScopeMismatch
- PASS: [counterLink / acceptCounter] B counters, A accepts the counter
- PASS: [counterLink / acceptCounter] counterLink requires Proposed, non-zero scope, active nodes, not paused
- PASS: [counterLink / acceptCounter] B cannot counter its own counter
- PASS: [counterLink / acceptCounter] acceptCounter requires Countered
- PASS: [counterLink / acceptCounter] acceptCounter enforces ScopeMismatch, active nodes and pause
- PASS: [counterLink / acceptCounter] A re-proposing invalidates B's counter (acceptCounter → NotCountered)
- PASS: [rejectLink] B rejects a Proposed; non-parties may not
- PASS: [rejectLink] A withdraws its own Proposed
- PASS: [rejectLink] A rejects a Countered; non-parties may not
- PASS: [rejectLink] B withdraws its own Countered
- PASS: [rejectLink] withdrawing a stale proposal / counter on an Active link keeps the agreement
- PASS: [rejectLink] reverts with nothing pending
- PASS: [rejectLink] keeps an Active agreement in force when a renegotiation is rejected
- PASS: [rejectLink] stays available while paused
- PASS: [renegotiation] keeps B's grant across a renegotiation (grant is not cleared on activation)
- PASS: [renegotiation] accepting a new proposal on an Active link bumps the version
- PASS: [setGrant] requires an Active link and only acts on links[from][msg.sender]
- PASS: [setGrant] sets and clears the grant, bumping the version each time
- PASS: [setGrant] stays available while paused
- PASS: [setGrant] reverts on a revoked link
- PASS: [revokeLink] A revokes an Active link: (Revoked, None), grant cleared, version++
- PASS: [revokeLink] B can revoke too
- PASS: [revokeLink] revoking a pending-only link does not bump the version
- PASS: [revokeLink] only parties can revoke
- PASS: [revokeLink] reverts with nothing to revoke (None / already Revoked)
- PASS: [revokeLink] a revoked link can be re-proposed and re-activated; version continues
- PASS: [revokeLink] records revokedAtVersion only when an agreement was in force
- PASS: [revokeLink] stays available while paused
- PASS: [freezeNode] proposeLink reverts NodeInactive when initiator is frozen
- PASS: [freezeNode] proposeLink reverts NodeInactive when counterparty is frozen
- PASS: [freezeNode] acceptLink reverts NodeInactive when proposer is frozen
- PASS: [freezeNode] acceptLink reverts NodeInactive when recipient is frozen
- PASS: [freezeNode] counterLink reverts NodeInactive when proposer is frozen
- PASS: [freezeNode] counterLink reverts NodeInactive when recipient is frozen
- PASS: [freezeNode] acceptCounter reverts NodeInactive when initiator is frozen
- PASS: [freezeNode] acceptCounter reverts NodeInactive when counterparty is frozen
- PASS: [freezeNode] Proposed link can still be closed via rejectLink after initiator is frozen
- PASS: [freezeNode] Proposed link can still be closed via rejectLink after counterparty is frozen
- PASS: [freezeNode] Countered link can still be closed via rejectLink after initiator is frozen
- PASS: [freezeNode] Countered link can still be closed via rejectLink after counterparty is frozen
- PASS: [freezeNode] Active link can still have grants cleared and be revoked by the frozen node
- PASS: [freezeNode] frozen node can still clear its grant, and the active counterparty can revoke the link

### EmbassyRegistry (31)

- PASS: [deployment] sets the initial owner
- PASS: [deployment] reverts with a zero initial owner
- PASS: [deployment] transfers ownership in two steps
- PASS: [register] registers a node with keyVersion 1
- PASS: [register] reports unknown nodes as inactive with keyVersion 0
- PASS: [register] reverts when already active
- PASS: [register] reverts on a zero encryption key
- PASS: [register] enforces endpoint length 1..256 bytes
- PASS: [register] enforces display name length 1..64 bytes (bytes, not characters)
- PASS: [register] accepts multibyte UTF-8 display names up to exactly 64 bytes
- PASS: [register] rejects ASCII control bytes (0x00–0x1F, 0x7F) in endpoint and display name
- PASS: [register] is blocked while paused and allowed again after unpause
- PASS: [rotateKey] bumps keyVersion and records a normal rotation
- PASS: [rotateKey] records an emergency rotation
- PASS: [rotateKey] reverts on a zero key
- PASS: [rotateKey] reverts for unregistered and deregistered nodes
- PASS: [rotateKey] stays available while paused
- PASS: [updateEndpoint / updateDisplayName] updates the endpoint and emits both fields
- PASS: [updateEndpoint / updateDisplayName] updates the display name and emits both fields
- PASS: [updateEndpoint / updateDisplayName] rejects control bytes on update
- PASS: [updateEndpoint / updateDisplayName] validates lengths
- PASS: [updateEndpoint / updateDisplayName] reverts for inactive nodes
- PASS: [updateEndpoint / updateDisplayName] stays available while paused
- PASS: [deregister] deactivates but keeps keyVersion
- PASS: [deregister] reverts when not active
- PASS: [deregister] stays available while paused
- PASS: [deregister] never resets keyVersion across deregister/register
- PASS: [renounceOwnership] always reverts RenounceDisabled (owner, stranger, while paused)
- PASS: [renounceOwnership] after a two-step transfer the new owner can pause/unpause but not renounce
- PASS: [pause access control] only the owner can pause/unpause
- PASS: [pause access control] the owner has no power over node records

### EmbassyRegistry v2 (20)

- PASS: [EIP-712 domain] is EmbassyRegistry / 2 on this chain and contract
- PASS: [EIP-712 domain] type hashes match the ADR strings
- PASS: [register with owner signature] binds the owner, consumes the nonce and emits NodeOwnerBound
- PASS: [register with owner signature] rejects a zero owner and owner == operator
- PASS: [register with owner signature] rejects a signature by anyone but the named owner
- PASS: [register with owner signature] binds the signature to node, key, nonce and contract
- PASS: [register with owner signature] rejects an expired deadline and accepts deadline == now
- PASS: [register with owner signature] rejects malformed and high-s signatures
- PASS: [register with owner signature] a used signature cannot be replayed after deregister
- PASS: [register with owner signature] keeps the bound owner: re-registration with another owner fails
- PASS: [register with owner signature] the owner wallet cannot edit the node record
- PASS: [setOfficer] adds and removes an officer with the owner's signature
- PASS: [setOfficer] the operator alone cannot add an officer
- PASS: [setOfficer] a signature is bound to officer, flag and nonce (no replay)
- PASS: [setOfficer] rejects a zero officer, the operator itself and expired signatures
- PASS: [setOfficer] only an active node can call it
- PASS: [freezeNode] anyone relays the owner's signature; the node goes inactive for good
- PASS: [freezeNode] works while paused and after the operator deregistered
- PASS: [freezeNode] rejects the operator's own signature, stale nonces, unknown nodes and expiry
- PASS: [freezeNode] EmbassyJobs sees a frozen node as inactive
