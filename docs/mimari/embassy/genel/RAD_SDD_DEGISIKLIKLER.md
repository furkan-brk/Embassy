# RAD ve SDD değişiklik metni

24 Aralık 2026. Gerekçeler: [RAD_SDD_UYUM.md](RAD_SDD_UYUM.md). Belge dili İngilizce olduğu için metin de İngilizce.

## A. RAD

89 değişikliğin hepsi `../kaynak/RAD_Agent_Tale_Embassy_v2.docx` içinde işli. Word'de tek tek kabul veya reddetmek için `../kaynak/RAD_Agent_Tale_Embassy_v2_izli.docx` kullanılır. Drive'daki asıl dosyaya dokunulmadı.

### A.1 Metin

| Yer | Eski | Yeni |
|---|---|---|
| 1.2 Within the scope | a Solidity smart contract on the Monad testnet for the node directory | Solidity smart contracts on the Monad testnet for the node directory |
| 1.2 Within the scope | (new paragraph after “User interfaces: Flutter Web dashboard …”) | Key management and recovery: scheduled and emergency rotation of the node encryption key; a manual backup of the node database, and its restore into an empty database with a report of the missing audit entries. |
| 1.2 Within the scope | (new paragraph after “Evaluation study: comparison of local and cloud LLMs …”) | Additional work that is not needed for the success criteria: an assistant in the dashboard (Dungeon Master) that answers questions about the node, and optional module licences for a node. |
| 1.2 Outside the scope | High availability clustering of a node, backup/restore automation and disaster recovery beyond restart recovery. | High availability clustering of a node, scheduled (automatic) backups and disaster recovery beyond restart recovery and the manual backup and restore of FR-N8. |
| 1.2 Assumptions | The user interfaces are in English. | The user interfaces are in English and Turkish. |
| 1.4 Acronyms | (new paragraph after “EIP-191: Ethereum Improvement Proposal 191 …”) | EIP-712: Ethereum Improvement Proposal 712, typed structured data signing; used for the signatures of the node owner and the officers that the smart contracts verify [24]. |
| Table 4, FR-N4 | The system shall support the roles Administrator, Officer and Auditor, assigned by wallet address, and shall enforce the permissions of each role on the server side. | The system shall support the roles Administrator, Officer and Auditor, assigned by wallet address, and shall enforce the permissions of each role on the server side. The Administrator role is split into the Owner, whose wallet registers the node, appoints officers and can freeze the node, and the Operator, who runs the node day to day. Officers shall be recorded in the on-chain node directory with the signature of the Owner. |
| Table 4, FR-N5 | verifying the wallet signature over the node public key | verifying that each request is signed by the wallet of an active node in the on-chain directory |
| Table 4 | (new row) | FR-N7 \| The system shall let an Administrator rotate the encryption key of the node. After a scheduled rotation the previous key shall be kept for a configurable grace period so that data in transit can still be opened; after an emergency rotation the previous key shall be destroyed at once and marked as compromised on-chain. |
| Table 4 | (new row) | FR-N8 \| The system shall provide a manual backup of the node database and a restore into an empty database, and shall report after a restore which audit entries are missing compared with the audit head anchored on-chain. |
| Table 6, FR-A2 | signed with the company wallet | signed by the officer with an EIP-712 wallet signature |
| Table 6, FR-A5 | shall be recorded on-chain with the officer's signature | shall be recorded on-chain with the officer's EIP-712 signature, which the contract verifies |
| Table 6, FR-A6 | only by consent of both parties | only by consent of both parties within 14 days |
| Table 8, FR-H3 | (officer wallet, decision, timestamp, signature over the content hash) | (officer wallet, decision, time, and an EIP-712 signature over the agreement id, report id, content hash and a deadline); the contract verifies the signature of an approval again when the report is anchored |
| Table 9, FR-D2 | sign the envelope with the provider node key | sign the envelope with the wallet key of the provider node |
| Table 9, FR-D5 | or raise a dispute on-chain with the computed hash. | or raise a dispute on-chain with the computed hash. A Requester Officer may also dispute a verified report manually with a signed reason, of which only the hash is written on-chain. |
| Table 12, UC-01 | FR-N1, FR-N2, FR-N6 | FR-N1, FR-N2, FR-N6, FR-N7, FR-N8 |
| Table 13, UC-01 | (X25519 for encryption, Ed25519 for envelope signing) | (X25519 for encryption, a secp256k1 wallet key for transactions, peer requests and envelopes, Ed25519 for signed exports) |
| Table 13, UC-01 | Embassy asks the Administrator to sign the registration message with the company wallet (EIP-191). | Embassy asks the Administrator to sign the registration message with the wallet of the node owner (EIP-712). |
| Table 13, UC-01 | Embassy submits registerNode(nodeId, publicKey, endpointUrl) to the node directory contract | Embassy submits register(publicKey, endpointUrl, displayName, owner, deadline, ownerSignature) to the node directory contract |
| Table 13, UC-01 | Return to step 8 of the normal flow; the contract call is updateNode instead of registerNode. | Embassy submits updateEndpoint or rotateKey to the node directory contract and waits for the confirmation. |
| Table 13, UC-01 | Embassy keeps the previous public key as "retired" for 7 days so in-flight envelopes can still be verified. | After a scheduled rotation Embassy keeps the previous private key for the grace period (24 hours by default) plus the retention time of inbound data (7 days by default) so that envelopes in transit can still be opened. After an emergency rotation the previous key is destroyed at once and marked as compromised on-chain. |
| Table 13, UC-01 | (new steps after “After a scheduled rotation Embassy keeps …”) | 1.2 Back up and restore the node / 1. Administrator creates a backup of the node database and stores it separately from the sealed key file. / 2. Administrator restores the backup into an empty database; Embassy verifies the audit chain and reports the entries that are missing compared with the anchored audit head. |
| Table 13, UC-01 | FR-N1, FR-N2, FR-N6 | FR-N1, FR-N2, FR-N6, FR-N7, FR-N8 |
| Table 19, UC-07 | The officer signs the terms with the company wallet; | The officer signs the terms with their own wallet; |
| Table 19, UC-07 | signs the terms with the wallet (EIP-191) | signs the terms with the wallet (EIP-712) |
| Table 19, UC-07 | proposeAgreement(agreementId, providerWallet, templateHash, termsHash, validUntil) | proposeAgreement(agreementId, providerWallet, templateHash, termsHash, validUntil, maxRuns, deadline, officerSignature) |
| Table 25, UC-13 | (officer wallet, decision, timestamp, signature over contentHash) | (officer wallet, decision, time, EIP-712 signature over agreementId, reportId, contentHash and deadline) |
| Table 25, UC-13 | Embassy asks for a wallet signature over (contentHash, agreementId, decision, timestamp). | Embassy asks for an EIP-712 wallet signature over (agreementId, reportId, contentHash, deadline). |
| Table 27, UC-15 | Provider Embassy submits anchorReport(agreementId, reportId, contentHash) to the contract | Provider Embassy submits anchorReport(agreementId, reportId, contentHash, deadline, approvalSignature) to the contract, which verifies the signature of the officer |
| Table 27, UC-15 | checks the signature against the provider's public key and the idempotency key | checks that the envelope is signed by the wallet of the provider node and checks the idempotency key |
| Table 27, UC-15 | (new steps after “Requester Embassy returns the previous acknowledgement …”) | 15.3 Manual dispute / 1. The Requester Officer selects "Dispute" on a verified report, enters a reason and signs it (EIP-712). / 2. Requester Embassy submits manuallyDisputeReport with the hash of the reason and appends REPORT_DISPUTED. |
| Table 36, UC-24 | Administrator approves, rejects or retries items (UC-13 to UC-15). | Administrator starts runs and retries deliveries. Approving or rejecting a report still needs the wallet signature of an Officer (UC-13, UC-14). |
| Table 38, SCN-01 | with the model llama3.1:8b. | with the model qwen3.5:9b. |
| Table 38, SCN-01 | (http://localhost:11434, llama3.1:8b) | (http://localhost:11434, qwen3.5:9b) |
| Table 38, SCN-01 | registerNode is confirmed after 11 s | the register transaction is confirmed after 11 s |
| 3.3 introduction | Categories that do not apply (for example regional localisation) are omitted. | Categories that do not apply are omitted. |
| Table 50, NFR-R4 | (wait for the configured number of confirmations) | (state changes are taken only from finalized blocks) |
| Table 53, NFR-I2 | The smart contract shall be written | The smart contracts shall be written |
| Table 53, NFR-I5 | Node state shall be kept in an embedded store (file-based or SQLite) so that no external database server is required on the company side. | Node state shall be kept in a PostgreSQL database that runs next to the node inside the company network and is started by the same docker compose file; ciphertext blobs shall be kept in a local file store. No database or storage service outside the company shall be required. |
| Table 53, NFR-I6 | All third-party libraries shall have a licence from the allowed set (MIT, BSD, Apache-2.0, ISC); a licence check shall run in the build pipeline. | All third-party libraries shall have a licence from the allowed set (MIT, BSD, Apache-2.0, ISC). An exception shall be named, justified and listed in the third-party notices; go-ethereum (LGPL-3.0) is such an exception. A licence check shall run in the build pipeline. |
| 3.3 Implementation | (new paragraph after Table 53) | Note on NFR-I5: the first version of this document required an embedded store. The requirement was changed because the reused Agent Tale services already work with PostgreSQL, and a second database engine would have doubled the migrations and tests. The database stays inside the company network, so the privacy goals are not affected; the cost is one more container to operate. |
| Table 54, NFR-X3 | signed by the sender's node key | signed with the wallet key of the sender's node |
| 3.4.3 Supporting specifications | Table 59 lists the interface of the smart contract that is needed to realise the requirements. It extends the two-party EIP-191 signature pattern of the existing CaseBridgeConsensus contract. | Table 59 lists the interface of the smart contracts that is needed to realise the requirements. EmbassyRegistry holds the node directory and the officers, EmbassyAgreements the agreements, report anchors, receipts, disputes and audit heads, and EmbassyJobs the tool links and jobs. The node wallet sends every transaction and pays the gas; the decisions of the owner and the officers are passed as EIP-712 signatures with a deadline and verified by the contracts. |
| Table 59 caption | Interface of the EmbassyRegistry smart contract (analysis level) | Interface of the Embassy smart contracts (analysis level) |
| Table 59 | registerNode / updateNode (nodeId, publicKey, endpoint) | EmbassyRegistry: register (publicKey, endpoint, displayName, owner, deadline, ownerSignature), updateEndpoint, updateDisplayName, deregister |
| Table 59 | Caller owns nodeId; endpoint not empty | Owner signature valid; endpoint not empty; updates only for an active node |
| Table 59 | Stores or updates the node record; NodeRegistered / NodeUpdated | Stores or updates the node record; NodeRegistered / NodeUpdated / NodeDeregistered |
| Table 59 | proposeAgreement (agreementId, provider, templateHash, termsHash, validUntil) | EmbassyAgreements: proposeAgreement (agreementId, provider, templateHash, termsHash, validUntil, maxRuns, deadline, officerSignature) |
| Table 59 | Both nodes registered; id unused; validUntil in the future | Both nodes registered; id unused; validUntil in the future; officer signature valid |
| Table 59 | acceptAgreement (agreementId, signature) | acceptAgreement (agreementId, deadline, officerSignature) |
| Table 59 | rejectAgreement (agreementId, reasonHash) | rejectAgreement (agreementId, reasonHash, deadline, officerSignature) |
| Table 59 | cancelAgreement (agreementId) | cancelAgreement (agreementId, deadline, officerSignature) |
| Table 59 | requestCancellation (agreementId) | requestCancellation (agreementId, deadline, officerSignature) |
| Table 59 | when both parties requested: status Cancelled; | when both parties requested within 14 days: status Cancelled; |
| Table 59 | anchorReport (agreementId, reportId, contentHash) | anchorReport (agreementId, reportId, contentHash, deadline, approvalSignature) |
| Table 59 | Status Active and not expired; reportId unused | Status Active and not expired; reportId unused; signature of an officer of the provider valid |
| Table 59 | getNode, getAgreement, getReport, isActive (views) | nodes, agreements, anchors, isOfficer, isActive (views) |
| Table 59 | (new row) | setOfficer (officer, active, deadline, ownerSignature), freezeNode (node, deadline, ownerSignature) \| Node wallet (setOfficer); anyone with the owner signature (freezeNode) \| Owner signature valid and not expired \| Adds or removes an officer, or stops the node; OfficerSet / NodeFrozen |
| Table 59 | (new row) | rotateKey (newPublicKey, compromised) \| Node wallet \| Node active \| Increases the key version and optionally marks the previous key as compromised; NodeKeyRotated |
| Table 59 | (new row) | manuallyDisputeReport (agreementId, reportId, reasonHash, deadline, officerSignature) \| Requester wallet \| Receipt confirmed; signature of an officer of the requester valid \| Records a dispute raised by a person; ReportManuallyDisputed |
| Table 59 | (new row) | EmbassyJobs: proposeLink, counterLink, acceptCounter, acceptLink, setGrant, rejectLink, revokeLink \| Node wallet of either party, depending on the step \| Both nodes active; the expected scope hash is named on acceptance \| Changes the state or version of a tool link; LinkProposed, LinkCountered, LinkActivated, LinkGrantSet, LinkRejected, LinkRevoked |
| Table 59 | (new row) | EmbassyJobs: createJob, acceptJob, rejectJob, cancelJob, completeJob \| Sender (create, cancel) or receiver (accept, reject, complete) \| Active link; the state of the job allows the step \| Stores only hashes, blob ids, sizes and reason codes; JobCreated, JobAccepted, JobRejected, JobCancelled, JobCompleted |
| Table 60 | POST /peer/v1/pairing/request | POST /peer/v1/messages, kind pair.request |
| Table 60 | Sender node record, wallet signature over the node public key | Sender node record; the request is signed by the node wallet |
| Table 60 | POST /peer/v1/pairing/accept | POST /peer/v1/messages, kinds pair.accept, pair.reject and pair.revoke |
| Table 60 | Confirm pairing | Confirm, refuse or end a pairing |
| Table 60 | Signed acceptance | Signed answer |
| Table 60 | POST /peer/v1/agreements | POST /peer/v1/messages, kind agreement.terms |
| Table 60 | POST /peer/v1/agreements/{id}/status | POST /peer/v1/messages, kinds agreement.change_request and agreement.terms_mismatch |
| Table 60 | Notify status changes (accepted, rejected, cancelled, cancellation request) | Ask for changed terms, or report terms that do not match the on-chain hash. Accepted, rejected and cancelled agreements are not announced here; both nodes read them from finalized contract events |
| Table 60 | New status, transaction hash, optional reason | Agreement id, message or computed hash |
| Table 60 | POST /peer/v1/reports | POST /peer/v1/messages, kind report.deliver |
| Table 60 | POST /peer/v1/messages | GET /peer/v1/links/{from}/{to}/scope |
| Table 60 | Status message without data | Read the full tool list of a link version, which is then compared with the on-chain scope hash |
| Table 60 | Agreement id, message code (for example report cannot be provided) | Scope hash; answered only to the two parties of the link |
| Table 60 | UC-14 | UC-19, UC-20 |
| Table 60 | Reachability check | Reachability check; the only request without a signature |
| Table 60 | (new row) | GET /v1/blobs/{blobId} (separate port) \| Fetch the encrypted payload or result of a job \| Job id and an EIP-712 signature of the wallet recorded in the job; every failure gives the same 404 \| UC-21, UC-22 |
| Table 61 | NODE_REGISTERED, NODE_UPDATED | NODE_REGISTERED, NODE_UPDATED, NODE_FROZEN, OFFICER_SET |
| Table 61 | registerNode / updateNode tx | register, updateEndpoint, rotateKey, freezeNode or setOfficer tx |
| Table 61 | (new row) | LINK_PROPOSED, LINK_COUNTERED, LINK_ACTIVATED, LINK_GRANT_SET, LINK_REJECTED, LINK_REVOKED \| Federation \| Transaction hash of the link event \| EmbassyJobs link tx |
| Table 61 | (new row) | JOB_STATUS_CHANGED, JOB_CANCEL_REQUESTED, BLOB_EXPIRED \| Federation \| Job id, state, payload hash, reason code \| EmbassyJobs job tx |
| Table 61 | (new row) | AGREEMENT_LORE_SET, REPORT_LORE_INDEXED, REPORT_LORE_REMOVED \| Receiver \| Report id, agreement id, number of chunks \| - |
| Table 61 | (new row) | DEVICE_PAIRED, DEVICE_REVOKED \| Auth \| Device id, officer wallet \| - |
| Table 59 | signature over termsHash valid | signature of an officer of the provider valid |
| 4.2 Task 3.5 | Storage model for the embedded store | Storage model for the node database |
| 4.2 Task 4.5 | Platform endpoints and embedded database schema | Platform endpoints and node database schema |
| 6 References | (new paragraph after “[23] …”) | [24] Ethereum Improvement Proposals, EIP-712: Typed structured data hashing and signing. https://eips.ethereum.org/EIPS/eip-712 |

### A.2 Şekiller

Şekiller resim olduğu için v2 dosyasında **eski halleriyle duruyor**; yeniden çizilmeleri gerekiyor.

| Şekil | Düzeltme |
|---|---|
| 1, mimari | "EmbassyRegistry contract" → "Embassy contracts" |
| 7, anlaşma sırası | 3. adım EIP-191 → EIP-712; 5. ve 13. adımların imzaları Tablo 59'a göre; 8. adım `POST /peer/v1/messages` |
| 9, teslimat sırası | Zarf sabitlemeden sonra şifrelenmeli; `anchorReport` ve `confirmReceipt` parametreleri Tablo 59'a göre; 6. adım `POST /peer/v1/messages` |
| 10, denetim doğrulama | Çizim doğru; 6–8. adımların kodu eksik (FR-U4) |
| 18, 22 ve 24, ekran taslakları | Model adı `llama3.1:8b` → `qwen3.5:9b`; istenirse gerçek ekran görüntüleri |

Bakıldı, değişiklik gerekmiyor: 5, 6, 8, 10a, 13, 14 (`RUN_REQUESTED` için kod eksik), 15, 16. Bakılmadı: 2, 3, 4, 6a, 10b, 11, 12 ve ek durum diyagramları.

## B. SDD

Drive'da yalnız PDF var. Aşağıdaki metin Word aslına elle girilecek. Girişteki (EIP-191, FR-N3) imza doğru; değiştirilmemeli.

### B.1 Metin

| Yer | Eski | Yeni |
|---|---|---|
| Table 5, "OpenAPI import … service discovery" | Simplified: CIDR scan of approved ranges; Docker socket probe only if time permits | Full for approved address ranges |
| Table 5, Lore ingestion (UC-25) | Simplified: local chunk index; integration with an external Lore service is future work | Full: verified reports are chunked and indexed on the requester node when the Requester Officer enables it |
| Table 5, UC-18 to UC-23 | Future work | Full: node directory, tool links, grants, remote jobs and blob retention run on the node |
| Table 5, UC-24 | Future work (basic admin console only) | Full: a terminal client manages several nodes |
| Table 5, key rotation | Future work; manual procedure in the runbook | Full: scheduled and emergency rotation of the X25519 key |
| 3, steps of Figure 2 | its Ed25519 and X25519 public keys in EmbassyRegistry.sol | its X25519 public key and its owner in EmbassyRegistry.sol; the node is identified by its wallet address |
| 3, steps of Figure 2 | signs the decision with EIP-191; Node B submits acceptAgreement(agreementId, signature) | signs the decision with EIP-712; Node B submits acceptAgreement(agreementId, deadline, officerSignature) |
| 3, steps of Figure 2 | signs the decision with EIP-191; Node B anchors the SHA-256 contentHash with anchorReport | signs the approval with EIP-712; Node B anchors the SHA-256 contentHash with anchorReport, and the contract verifies the signature |
| 3, steps of Figure 2 | delivers it in an Ed25519-signed request over TLS 1.3 | delivers it over TLS in a request signed with the node wallet key (secp256k1) |
| 3.2.1 | biometric-secured EIP-191 report approvals | report approvals signed in the officer's wallet application (EIP-712) |
| 3.2.1 | The RBACAuthorizer strictly enforces Administrator, Officer, and Auditor roles | The RBACAuthorizer strictly enforces the Owner and Operator parts of the Administrator role and the Officer and Auditor roles |
| 3.2.5 | requires an EIP-191 personal_sign signature over the tuple (contentHash, agreementId, decision, timestamp) before any anchoring or delivery can occur | requires an EIP-712 signature over ReportApproval(agreementId, reportId, contentHash, deadline) before any anchoring or delivery can occur; a rejection is signed as ReportDecision and stays off-chain |
| 3.2.5 | signs the envelope with the node's Ed25519 key | signs the envelope with the node wallet key |
| 3.2.6 | the officer's EIP-191 signature is passed as a parameter (for example acceptAgreement(agreementId, signature)) | the officer's EIP-712 signature and its deadline are passed as parameters (for example acceptAgreement(agreementId, deadline, officerSignature)) |
| 3.2.6 | wraps EmbassyRegistry.sol (node directory, agreements, report anchors, receipts, disputes and audit heads) and EmbassyJobs.sol (tool links and jobs) | wraps EmbassyRegistry.sol (node directory and officers), EmbassyAgreements.sol (agreements, report anchors, receipts, disputes and audit heads) and EmbassyJobs.sol (tool links and jobs) |
| 3.2.6 | the EmbeddedAndRelationalStore manages the SQLite 3 database in WAL mode together with an atomic file store | the EmbeddedAndRelationalStore manages the node's PostgreSQL database together with an atomic file store |
| Table 7, entity objects | persisted atomically in SQLite (WAL, synchronous=FULL) and in the file store | persisted in PostgreSQL transactions and in the file store |
| 3.3 and Table 9, LLM | Llama-3.1-8B-Instruct … used under the Llama 3.1 Community License [24] | Phi-3.5-mini by default; qwen3.5:9b in the demonstration. The licence of each model is recorded before use (NFR-L3) |
| Table 9, persistent store | Embedded SQLite 3 (WAL mode). A separate database server such as PostgreSQL would add administration effort and violate NFR-I5 | PostgreSQL 16. The reused Agent Tale packages already work with PostgreSQL; a second engine would have doubled the migrations and tests. It is started by the node's compose file and stays inside the company network, as the revised NFR-I5 requires. The cost is one more container |
| 3.4 | Persistent node state is stored without an external database server (NFR-I5). The relational data is kept in an embedded SQLite 3 database in Write-Ahead Logging mode (…) | Persistent node state is stored in a PostgreSQL database that runs next to the node inside the company network (NFR-I5). A committed transaction is flushed to disk before it is acknowledged (NFR-R2) |
| 3.4 | Figure 12 shows the relational schema with its twenty tables | Figure 12 shows the core tables of the relational schema |
| Table 10, approvals | Decision, reason, EIP-191 signature, decision time | Decision, reason, EIP-712 signature, deadline, decision time |
| Table 10, tool links and jobs | tool_links, remote_jobs | embassy_links, embassy_link_scopes, embassy_scope_lists, embassy_jobs, embassy_blobs (the first two names exist but are unused, ADR-K19) |
| 3.4, backup | The database is backed up daily with SQLite's online backup API, which produces a consistent copy while the node runs | An Administrator creates a logical backup with embassyctl backup while the node runs and restores it into an empty database with embassyrestore. Backups are not scheduled automatically |
| 3.5, authentication | Peers authenticate every request with an Ed25519 signature | Peers authenticate every request with a signature of the node wallet (secp256k1) |
| 3.5, key management | publishes the new public key with updateNode and keeps the old key for a grace period | publishes the new X25519 key with rotateKey. A scheduled rotation keeps the old key for the grace period plus the retention time of inbound data; an emergency rotation destroys it at once |
| UC-B1 | The chain worker submits registerNode | The owner signs the registration (EIP-712) and the chain worker submits register |
| UC-B2 | SQLite checkpoints the WAL (PRAGMA wal_checkpoint(TRUNCATE)) | the database connections are closed after the last transaction |
| UC-B3 | SQLite replays committed WAL transactions and discards uncommitted ones | PostgreSQL recovers committed transactions and discards uncommitted ones |
| Table 14, `/admin/mcp` | POST /api/v1/admin/mcp | POST /admin/mcp, a local surface for the terminal client with its own token |
| Tables 18, 26, 31 | officerSig as a plain signature | officerSig carries the EIP-712 signature and its deadline |
| Table 22, peer API | separate pairing, agreements, status and reports endpoints | one POST /peer/v1/messages with a kind field, GET /peer/v1/health and GET /peer/v1/links/{from}/{to}/scope (as in RAD Table 60) |
| Table 29, IChainRegistry | RegisterNode, UpdateNode, SubmitProposal, SubmitDecision, SubmitCancellation | These writes go through IChainAnchorService.SubmitAgreement and the setup wizard, because they need the owner or officer signature with its deadline (ADR-K19) |

**Değiştirilmeyenler:** UC-B4'teki yedek RPC adresi ve Tablo 5'teki "mainnet yok" satırı. Yedek RPC kodda yok; yapılacak iş olarak duruyor.

### B.2 Şekiller

Gözle bakılanlar:

| Şekil | Düzeltme |
|---|---|
| 2 | Kontrat kutusuna `EmbassyAgreements.sol` eklenmeli |
| 12a | `approvals.eip191_signature` → EIP-712 imzası ve süre sonu |
| 12b | `ed25519_pub` kaldırılmalı; `tool_links` ve `remote_jobs` yerine kullanılan tablolar |
| 15 | 3. ve 12. adımlar tek `/peer/v1/messages`; 4. ve 10. adımlardaki EIP-191 → EIP-712 |

Metne göre etkilenmesi beklenen, ama tek tek bakılmayanlar: 3, 7, 9, 10, 11, 13, 14, 16. Aranacak sözcükler: SQLite, Ed25519, EIP-191, Llama, `registerNode`.
