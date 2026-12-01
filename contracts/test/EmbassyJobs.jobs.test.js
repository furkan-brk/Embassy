const { expect } = require("chai");
const { ethers } = require("hardhat");
const fs = require("fs");
const path = require("path");
const {
  h, ZERO, FAR, scopeCanonical, scopeHash, jobIdPreimage, computeJobId,
  deployEmbassy, registerNode, activateLink, registerAs, ownerFor, signFreeze,
} = require("./helpers/embassy");

// JobState { None, Open, Accepted, Rejected, Cancelled, Completed }
const J = { None: 0n, Open: 1n, Accepted: 2n, Rejected: 3n, Cancelled: 4n, Completed: 5n };

const VECTORS_FILE = path.join(__dirname, "vectors", "embassy-vectors.json");

describe("EmbassyJobs — jobs", function () {
  let registry, jobs, jobsAddr, chainId;
  let owner, A, B, C, stranger;

  const SCOPE = h("scope");
  const PAYLOAD = h("payload-envelope");
  const BLOB = h("payload-blob-id");
  const RESULT = h("result-envelope");
  const RBLOB = h("result-blob-id");
  const SIZE = 1024;

  /** createJob from A → B with B's current key version; returns jobId. */
  async function createJob(from = A, to = B, payload = PAYLOAD) {
    const kv = await registry.keyVersionOf(to.address);
    const nonce = await jobs.senderNonce(from.address);
    await jobs.connect(from).createJob(to.address, kv, payload, BLOB, SIZE);
    return computeJobId(chainId, jobsAddr, from.address, nonce);
  }

  async function freeze(node) {
    const sig = await signFreeze(registry, ownerFor(node), node.address);
    await registry.freezeNode(node.address, FAR, sig);
  }

  beforeEach(async function () {
    [owner, A, B, C, stranger] = await ethers.getSigners();
    ({ registry, jobs } = await deployEmbassy(owner));
    jobsAddr = await jobs.getAddress();
    chainId = (await ethers.provider.getNetwork()).chainId;
    await registerNode(registry, A, "A");
    await registerNode(registry, B, "B");
    await registerNode(registry, C, "C");
    await activateLink(jobs, A, B, SCOPE);
  });

  describe("createJob", function () {
    it("creates an Open job with a sender-nonce jobId and emits JobCreated", async function () {
      const expectedId = computeJobId(chainId, jobsAddr, A.address, 0);
      expect(await jobs.connect(A).createJob.staticCall(B.address, 1, PAYLOAD, BLOB, SIZE)).to.equal(expectedId);
      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE))
        .to.emit(jobs, "JobCreated")
        .withArgs(expectedId, A.address, B.address, 1, 1, PAYLOAD, BLOB, SIZE);

      const j = await jobs.jobs(expectedId);
      expect(j.from).to.equal(A.address);
      expect(j.state).to.equal(J.Open);
      expect(j.linkVersion).to.equal(1);
      expect(j.toKeyVersion).to.equal(1);
      expect(j.to).to.equal(B.address);
      expect(j.payloadHash).to.equal(PAYLOAD);
      expect(j.resultHash).to.equal(ZERO);
      expect(await jobs.senderNonce(A.address)).to.equal(1);

      // second job → nonce 1, distinct id
      const id1 = computeJobId(chainId, jobsAddr, A.address, 1);
      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE))
        .to.emit(jobs, "JobCreated").withArgs(id1, A.address, B.address, 1, 1, PAYLOAD, BLOB, SIZE);
      expect(id1).to.not.equal(expectedId);
    });

    it("records the link version in force (after a grant change)", async function () {
      await jobs.connect(B).setGrant(A.address, h("grant"));               // v2
      const id = await createJob();
      expect((await jobs.jobs(id)).linkVersion).to.equal(2);
    });

    it("nonces are per sender", async function () {
      await activateLink(jobs, C, B, SCOPE);
      await createJob(A, B);
      const idC = await createJob(C, B);
      expect(idC).to.equal(computeJobId(chainId, jobsAddr, C.address, 0));
      expect(await jobs.senderNonce(C.address)).to.equal(1);
    });

    it("rejects self jobs, zero payload hash and zero size", async function () {
      await expect(jobs.connect(A).createJob(A.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "SelfJob");
      await expect(jobs.connect(A).createJob(B.address, 1, ZERO, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "ZeroPayloadHash");
      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, 0))
        .to.be.revertedWithCustomError(jobs, "ZeroPayloadSize");
    });

    it("requires an Active link (none / reverse / zero address / revoked / pending-only)", async function () {
      await expect(jobs.connect(A).createJob(C.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
      await expect(jobs.connect(B).createJob(A.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
      await expect(jobs.connect(A).createJob(ethers.ZeroAddress, 0, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
      await jobs.connect(A).proposeLink(C.address, SCOPE);
      await expect(jobs.connect(A).createJob(C.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
      await jobs.connect(B).revokeLink(A.address, B.address);
      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
    });

    it("rejects deregistered sender or recipient", async function () {
      await registry.connect(B).deregister();
      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
      await registerAs(registry, B, h("kB2"), "https://b", "B");      // keyVersion 2
      await registry.connect(A).deregister();
      await expect(jobs.connect(A).createJob(B.address, 2, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
    });

    it("rejects a stale (or future) recipient key version", async function () {
      await registry.connect(B).rotateKey(h("kB2"), false);                 // v2
      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "StaleKeyVersion").withArgs(1, 2);
      await expect(jobs.connect(A).createJob(B.address, 3, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "StaleKeyVersion").withArgs(3, 2);
      await expect(jobs.connect(A).createJob(B.address, 2, PAYLOAD, BLOB, SIZE))
        .to.emit(jobs, "JobCreated");
    });

    it("is blocked while paused", async function () {
      await jobs.pause();
      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "EnforcedPause");
    });
  });

  describe("acceptJob", function () {
    let id;
    beforeEach(async function () {
      id = await createJob();
    });

    it("recipient accepts an Open job", async function () {
      await expect(jobs.connect(B).acceptJob(id))
        .to.emit(jobs, "JobAccepted").withArgs(id, A.address, B.address);
      expect((await jobs.jobs(id)).state).to.equal(J.Accepted);
    });

    it("only the recipient (unknown ids too)", async function () {
      await expect(jobs.connect(A).acceptJob(id)).to.be.revertedWithCustomError(jobs, "NotJobRecipient");
      await expect(jobs.connect(C).acceptJob(id)).to.be.revertedWithCustomError(jobs, "NotJobRecipient");
      await expect(jobs.connect(B).acceptJob(12345n)).to.be.revertedWithCustomError(jobs, "NotJobRecipient");
    });

    it("requires Open", async function () {
      await jobs.connect(B).acceptJob(id);
      await expect(jobs.connect(B).acceptJob(id)).to.be.revertedWithCustomError(jobs, "JobNotOpen");
    });

    it("requires the link still Active", async function () {
      await jobs.connect(A).revokeLink(A.address, B.address);
      await expect(jobs.connect(B).acceptJob(id)).to.be.revertedWithCustomError(jobs, "LinkNotActive");
    });

    it("requires both nodes still registered", async function () {
      await registry.connect(A).deregister();
      await expect(jobs.connect(B).acceptJob(id))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
      await registerAs(registry, A, h("kA2"), "https://a", "A");
      await registry.connect(B).deregister();
      await expect(jobs.connect(B).acceptJob(id))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("still accepts a job encrypted to a key version that has since rotated", async function () {
      await registry.connect(B).rotateKey(h("kB2"), false);
      await expect(jobs.connect(B).acceptJob(id)).to.emit(jobs, "JobAccepted");
      expect((await jobs.jobs(id)).toKeyVersion).to.equal(1);
    });

    it("is blocked while paused", async function () {
      await jobs.pause();
      await expect(jobs.connect(B).acceptJob(id)).to.be.revertedWithCustomError(jobs, "EnforcedPause");
    });
  });

  describe("rejectJob", function () {
    let id;
    beforeEach(async function () {
      id = await createJob();
    });

    it("recipient rejects an Open job with a reason code", async function () {
      await expect(jobs.connect(B).rejectJob(id, 3))
        .to.emit(jobs, "JobRejected").withArgs(id, A.address, B.address, 3);
      expect((await jobs.jobs(id)).state).to.equal(J.Rejected);
    });

    it("only the recipient, only Open", async function () {
      await expect(jobs.connect(A).rejectJob(id, 0)).to.be.revertedWithCustomError(jobs, "NotJobRecipient");
      await jobs.connect(B).acceptJob(id);
      await expect(jobs.connect(B).rejectJob(id, 0)).to.be.revertedWithCustomError(jobs, "JobNotOpen");
    });

    it("a deregistered recipient can still reject (emergency key revocation, reason 6)", async function () {
      await registry.connect(B).rotateKey(h("kB2"), true);
      await registry.connect(B).deregister();
      await expect(jobs.connect(B).rejectJob(id, 6))
        .to.emit(jobs, "JobRejected").withArgs(id, A.address, B.address, 6);
    });
  });

  describe("cancelJob", function () {
    let id;
    beforeEach(async function () {
      id = await createJob();
    });

    it("sender cancels an Open job", async function () {
      await expect(jobs.connect(A).cancelJob(id))
        .to.emit(jobs, "JobCancelled").withArgs(id, A.address, B.address);
      expect((await jobs.jobs(id)).state).to.equal(J.Cancelled);
    });

    it("only the sender", async function () {
      await expect(jobs.connect(B).cancelJob(id)).to.be.revertedWithCustomError(jobs, "NotJobSender");
      await expect(jobs.connect(A).cancelJob(999n)).to.be.revertedWithCustomError(jobs, "NotJobSender");
    });

    it("cannot cancel a rejected job", async function () {
      await jobs.connect(B).rejectJob(id, 0);
      await expect(jobs.connect(A).cancelJob(id)).to.be.revertedWithCustomError(jobs, "JobNotOpen");
    });
  });

  describe("accept ↔ cancel race (ADR §5.3)", function () {
    let id;
    beforeEach(async function () {
      id = await createJob();
    });

    it("accept first: cancel reverts JobNotOpen, job stays Accepted", async function () {
      await jobs.connect(B).acceptJob(id);
      await expect(jobs.connect(A).cancelJob(id)).to.be.revertedWithCustomError(jobs, "JobNotOpen");
      expect((await jobs.jobs(id)).state).to.equal(J.Accepted);
    });

    it("cancel first: accept reverts JobNotOpen, job stays Cancelled", async function () {
      await jobs.connect(A).cancelJob(id);
      await expect(jobs.connect(B).acceptJob(id)).to.be.revertedWithCustomError(jobs, "JobNotOpen");
      expect((await jobs.jobs(id)).state).to.equal(J.Cancelled);
    });

    it("both in one block: exactly one wins, in tx order", async function () {
      await ethers.provider.send("evm_setAutomine", [false]);
      let accept, cancel;
      try {
        cancel = await jobs.connect(A).cancelJob(id, { gasLimit: 200000, gasPrice: 10n ** 11n });
        accept = await jobs.connect(B).acceptJob(id, { gasLimit: 200000, gasPrice: 10n ** 9n });
        await ethers.provider.send("evm_mine", []);
      } finally {
        await ethers.provider.send("evm_setAutomine", [true]);
      }
      expect((await cancel.wait()).status).to.equal(1);
      expect((await ethers.provider.getTransactionReceipt(accept.hash)).status).to.equal(0);
      expect((await jobs.jobs(id)).state).to.equal(J.Cancelled);
    });
  });

  describe("completeJob", function () {
    let id;
    beforeEach(async function () {
      id = await createJob();
    });

    it("recipient completes an Accepted job", async function () {
      await jobs.connect(B).acceptJob(id);
      await expect(jobs.connect(B).completeJob(id, RESULT, RBLOB, 2048, true))
        .to.emit(jobs, "JobCompleted").withArgs(id, A.address, B.address, RESULT, RBLOB, 2048, true);
      const j = await jobs.jobs(id);
      expect(j.state).to.equal(J.Completed);
      expect(j.resultHash).to.equal(RESULT);
    });

    it("emits ok=false for a failed tool call", async function () {
      await jobs.connect(B).acceptJob(id);
      await expect(jobs.connect(B).completeJob(id, RESULT, RBLOB, 1024, false))
        .to.emit(jobs, "JobCompleted").withArgs(id, A.address, B.address, RESULT, RBLOB, 1024, false);
    });

    it("requires recipient, Accepted and a non-zero result hash", async function () {
      await expect(jobs.connect(B).completeJob(id, RESULT, RBLOB, 1, true))
        .to.be.revertedWithCustomError(jobs, "JobNotAccepted");
      await jobs.connect(B).acceptJob(id);
      await expect(jobs.connect(A).completeJob(id, RESULT, RBLOB, 1, true))
        .to.be.revertedWithCustomError(jobs, "NotJobRecipient");
      await expect(jobs.connect(B).completeJob(id, ZERO, RBLOB, 1, true))
        .to.be.revertedWithCustomError(jobs, "ZeroResultHash");
      await jobs.connect(B).completeJob(id, RESULT, RBLOB, 1, true);
      await expect(jobs.connect(B).completeJob(id, RESULT, RBLOB, 1, true))
        .to.be.revertedWithCustomError(jobs, "JobNotAccepted");
    });
  });

  describe("revoke / deregister with jobs in flight", function () {
    it("after revoke an Open job can still be rejected or cancelled, not accepted", async function () {
      const id1 = await createJob();
      const id2 = await createJob();
      await jobs.connect(B).revokeLink(A.address, B.address);
      await expect(jobs.connect(B).acceptJob(id1)).to.be.revertedWithCustomError(jobs, "LinkNotActive");
      await expect(jobs.connect(B).rejectJob(id1, 4)).to.emit(jobs, "JobRejected");
      await expect(jobs.connect(A).cancelJob(id2)).to.emit(jobs, "JobCancelled");
    });

    it("revoke → re-propose → accept does not revive a job created before the revoke", async function () {
      const stale = await createJob();                                    // linkVersion 1
      await jobs.connect(A).revokeLink(A.address, B.address);             // v2, marker 2
      await activateLink(jobs, A, B, SCOPE);                              // v3
      expect((await jobs.links(A.address, B.address)).state).to.equal(1n);
      await expect(jobs.connect(B).acceptJob(stale)).to.be.revertedWithCustomError(jobs, "LinkNotActive");
      expect((await jobs.jobs(stale)).state).to.equal(J.Open);
      // a job created after the re-activation is accepted normally
      const fresh = await createJob();
      expect((await jobs.jobs(fresh)).linkVersion).to.equal(3);
      await expect(jobs.connect(B).acceptJob(fresh)).to.emit(jobs, "JobAccepted");
      // the stale one can still be closed by either side
      await expect(jobs.connect(B).rejectJob(stale, 4)).to.emit(jobs, "JobRejected");
    });

    it("a grant change (no revoke) does not invalidate earlier Open jobs", async function () {
      const id = await createJob();                                       // linkVersion 1
      await jobs.connect(B).setGrant(A.address, h("grant"));             // v2, no revoke
      await expect(jobs.connect(B).acceptJob(id)).to.emit(jobs, "JobAccepted");
    });

    it("after revoke an Accepted job can still be completed", async function () {
      const id = await createJob();
      await jobs.connect(B).acceptJob(id);
      await jobs.connect(A).revokeLink(A.address, B.address);
      await expect(jobs.connect(B).completeJob(id, RESULT, RBLOB, 1024, true)).to.emit(jobs, "JobCompleted");
    });

    it("deregister → re-register → accept an old job: accepted (documented behaviour)", async function () {
      // Actual behaviour: deregistration does not touch links or jobs, and acceptJob only
      // checks that both nodes are active *now*. After B re-registers (keyVersion 1 → 2)
      // an Open job encrypted to B's OLD key (toKeyVersion 1) is still acceptable on-chain.
      // Whether B can still decrypt it is an off-chain decision: if the old key is gone or
      // was compromised, B must rejectJob(id, 6) instead (ADR §3.3 reason "key revoked").
      // The same holds when the sender A deregisters and re-registers.
      const idB = await createJob();
      await registry.connect(B).deregister();
      await expect(jobs.connect(B).acceptJob(idB))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
      await registerAs(registry, B, h("kB2"), "https://b", "B");      // keyVersion 2
      await expect(jobs.connect(B).acceptJob(idB)).to.emit(jobs, "JobAccepted");
      const j = await jobs.jobs(idB);
      expect(j.toKeyVersion).to.equal(1);
      expect(await registry.keyVersionOf(B.address)).to.equal(2);

      const idA = await createJob();
      await registry.connect(A).deregister();
      await registerAs(registry, A, h("kA2"), "https://a", "A");
      await expect(jobs.connect(B).acceptJob(idA)).to.emit(jobs, "JobAccepted");
    });

    it("after the sender deregisters, its Open job can be cancelled / rejected and its Accepted job completed", async function () {
      const open1 = await createJob();
      const open2 = await createJob();
      const acc = await createJob();
      await jobs.connect(B).acceptJob(acc);
      await registry.connect(A).deregister();
      await expect(jobs.connect(A).cancelJob(open1)).to.emit(jobs, "JobCancelled");
      await expect(jobs.connect(B).rejectJob(open2, 4)).to.emit(jobs, "JobRejected");
      await expect(jobs.connect(B).completeJob(acc, RESULT, RBLOB, 1024, true)).to.emit(jobs, "JobCompleted");
    });
  });

  describe("freezeNode (F-CHN-07)", function () {
    it("createJob reverts NodeInactive when sender A is frozen", async function () {
      const kv = await registry.keyVersionOf(B.address);
      await freeze(A);
      await expect(jobs.connect(A).createJob(B.address, kv, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
    });

    it("createJob reverts NodeInactive when recipient B is frozen", async function () {
      const kv = await registry.keyVersionOf(B.address);
      await freeze(B);
      await expect(jobs.connect(A).createJob(B.address, kv, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("acceptJob reverts NodeInactive when sender A is frozen", async function () {
      const id = await createJob();
      await freeze(A);
      await expect(jobs.connect(B).acceptJob(id))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
    });

    it("acceptJob reverts NodeInactive when recipient B is frozen", async function () {
      const id = await createJob();
      await freeze(B);
      await expect(jobs.connect(B).acceptJob(id))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("open jobs can be rejected/cancelled and Accepted jobs completed when sender A is frozen", async function () {
      const openForReject = await createJob();
      const openForCancel = await createJob();
      const acceptedForComplete = await createJob();
      await jobs.connect(B).acceptJob(acceptedForComplete);

      await freeze(A);

      await expect(jobs.connect(B).rejectJob(openForReject, 5))
        .to.emit(jobs, "JobRejected").withArgs(openForReject, A.address, B.address, 5);
      await expect(jobs.connect(A).cancelJob(openForCancel))
        .to.emit(jobs, "JobCancelled").withArgs(openForCancel, A.address, B.address);
      await expect(jobs.connect(B).completeJob(acceptedForComplete, RESULT, RBLOB, 1024, true))
        .to.emit(jobs, "JobCompleted").withArgs(acceptedForComplete, A.address, B.address, RESULT, RBLOB, 1024, true);

      expect((await jobs.jobs(openForReject)).state).to.equal(J.Rejected);
      expect((await jobs.jobs(openForCancel)).state).to.equal(J.Cancelled);
      expect((await jobs.jobs(acceptedForComplete)).state).to.equal(J.Completed);
    });

    it("open jobs can be rejected/cancelled and Accepted jobs completed when recipient B is frozen", async function () {
      const openForReject = await createJob();
      const openForCancel = await createJob();
      const acceptedForComplete = await createJob();
      await jobs.connect(B).acceptJob(acceptedForComplete);

      await freeze(B);

      await expect(jobs.connect(B).rejectJob(openForReject, 6))
        .to.emit(jobs, "JobRejected").withArgs(openForReject, A.address, B.address, 6);
      await expect(jobs.connect(A).cancelJob(openForCancel))
        .to.emit(jobs, "JobCancelled").withArgs(openForCancel, A.address, B.address);
      await expect(jobs.connect(B).completeJob(acceptedForComplete, RESULT, RBLOB, 1024, true))
        .to.emit(jobs, "JobCompleted").withArgs(acceptedForComplete, A.address, B.address, RESULT, RBLOB, 1024, true);

      expect((await jobs.jobs(openForReject)).state).to.equal(J.Rejected);
      expect((await jobs.jobs(openForCancel)).state).to.equal(J.Cancelled);
      expect((await jobs.jobs(acceptedForComplete)).state).to.equal(J.Completed);
    });
  });

  describe("pause keeps closing paths open (ADR K8)", function () {
    it("reject / cancel / complete / revoke / setGrant work while paused; create / accept do not", async function () {
      const toReject = await createJob();
      const toCancel = await createJob();
      const toComplete = await createJob();
      const toAccept = await createJob();
      await jobs.connect(B).acceptJob(toComplete);

      await jobs.pause();
      await registry.pause();

      await expect(jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE))
        .to.be.revertedWithCustomError(jobs, "EnforcedPause");
      await expect(jobs.connect(B).acceptJob(toAccept)).to.be.revertedWithCustomError(jobs, "EnforcedPause");

      await expect(jobs.connect(B).rejectJob(toReject, 0)).to.emit(jobs, "JobRejected");
      await expect(jobs.connect(A).cancelJob(toCancel)).to.emit(jobs, "JobCancelled");
      await expect(jobs.connect(B).completeJob(toComplete, RESULT, RBLOB, 1024, true)).to.emit(jobs, "JobCompleted");
      await expect(jobs.connect(B).setGrant(A.address, h("g"))).to.emit(jobs, "LinkGrantSet");
      await expect(registry.connect(B).rotateKey(h("kB2"), true)).to.emit(registry, "NodeKeyRotated");
      await expect(jobs.connect(A).revokeLink(A.address, B.address)).to.emit(jobs, "LinkRevoked");
      // the last Open job is still closable after everything else
      await expect(jobs.connect(B).rejectJob(toAccept, 4)).to.emit(jobs, "JobRejected");
    });
  });

  // ── Seeded random op sequences: state-machine invariants ─────────────────────────
  describe("invariants (seeded PRNG)", function () {
    // mulberry32: tiny deterministic PRNG so a failure is reproducible from the seed.
    function mulberry32(seed) {
      let a = seed >>> 0;
      return function () {
        a = (a + 0x6d2b79f5) >>> 0;
        let t = a;
        t = Math.imul(t ^ (t >>> 15), t | 1);
        t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
      };
    }

    const TERMINAL = new Set([J.Rejected, J.Cancelled, J.Completed]);
    // Allowed single-step job transitions (same state = no-op).
    const NEXT = {
      [J.Open]: new Set([J.Open, J.Accepted, J.Rejected, J.Cancelled]),
      [J.Accepted]: new Set([J.Accepted, J.Completed]),
    };

    for (const seed of [1, 0xC0FFEE, 20261011]) {
      it(`job state monotonic, terminal states absorbing, link version non-decreasing (seed ${seed})`, async function () {
        this.timeout(120000);
        const rnd = mulberry32(seed);
        const pick = (arr) => arr[Math.floor(rnd() * arr.length)];
        const nodes = [A, B, C];
        const scopes = [h("s1"), h("s2"), h("s3")];
        const pairs = [];
        for (const x of nodes) for (const y of nodes) if (x !== y) pairs.push([x, y]);

        const jobIds = [];
        const jobState = new Map();       // id → last observed state
        const linkVersion = new Map();    // "x>y" → last observed version
        let ok = 0;

        const ops = [
          async () => { const [x, y] = pick(pairs); await jobs.connect(x).proposeLink(y.address, pick(scopes)); },
          async () => {
            const [x, y] = pick(pairs);
            const l = await jobs.links(x.address, y.address);
            await jobs.connect(y).acceptLink(x.address, l.pendingScopeHash);
          },
          async () => { const [x, y] = pick(pairs); await jobs.connect(y).counterLink(x.address, pick(scopes)); },
          async () => {
            const [x, y] = pick(pairs);
            const l = await jobs.links(x.address, y.address);
            await jobs.connect(x).acceptCounter(y.address, l.pendingScopeHash);
          },
          async () => { const [x, y] = pick(pairs); await jobs.connect(pick([x, y])).rejectLink(x.address, y.address); },
          async () => { const [x, y] = pick(pairs); await jobs.connect(pick([x, y])).revokeLink(x.address, y.address); },
          async () => { const [x, y] = pick(pairs); await jobs.connect(y).setGrant(x.address, pick([ZERO, ...scopes])); },
          async () => {
            // Prefer a pair whose link is Active so jobs actually get created.
            const active = [];
            for (const pr of pairs) if ((await jobs.links(pr[0].address, pr[1].address)).state === 1n) active.push(pr);
            const [x, y] = pick(active.length && rnd() < 0.9 ? active : pairs);
            const kv = await registry.keyVersionOf(y.address);
            const nonce = await jobs.senderNonce(x.address);
            await jobs.connect(x).createJob(y.address, kv, PAYLOAD, BLOB, SIZE);
            const id = computeJobId(chainId, jobsAddr, x.address, nonce);
            jobIds.push(id);
            jobState.set(id, J.Open);
          },
          async () => { if (jobIds.length) { const id = pick(jobIds); const j = await jobs.jobs(id); await jobs.connect(nodes.find((n) => n.address === j.to)).acceptJob(id); } },
          async () => { if (jobIds.length) { const id = pick(jobIds); const j = await jobs.jobs(id); await jobs.connect(nodes.find((n) => n.address === j.to)).rejectJob(id, 1); } },
          async () => { if (jobIds.length) { const id = pick(jobIds); const j = await jobs.jobs(id); await jobs.connect(nodes.find((n) => n.address === j.from)).cancelJob(id); } },
          async () => { if (jobIds.length) { const id = pick(jobIds); const j = await jobs.jobs(id); await jobs.connect(nodes.find((n) => n.address === j.to)).completeJob(id, RESULT, RBLOB, 1, rnd() < 0.5); } },
          async () => { const n = pick(nodes); await registry.connect(n).rotateKey(h(`k${rnd()}`), false); },
          async () => {
            const n = pick(nodes);
            if (await registry.isActive(n.address)) await registry.connect(n).deregister();
            else await registerAs(registry, n, h(`k${rnd()}`), "https://n", "N");
          },
          async () => { if (await jobs.paused()) await jobs.unpause(); else if (rnd() < 0.3) await jobs.pause(); },
        ];

        // Weighted op table: index → weight. Link activation and job creation are made
        // likelier so every seed actually builds jobs to walk through the state machine.
        const WEIGHTS = [3, 3, 1, 2, 1, 1, 1, 4, 3, 1, 1, 2, 1, 1, 1];
        const table = WEIGHTS.flatMap((w, i) => Array(w).fill(ops[i]));
        expect(WEIGHTS.length).to.equal(ops.length);

        for (let step = 0; step < 250; step++) {
          try {
            await pick(table)();
            ok++;
          } catch (e) {
            // Reverts are expected (random ops); anything else is a test bug.
            if (!/revert/i.test(String(e.message))) throw e;
          }

          for (const id of jobIds) {
            const now = (await jobs.jobs(id)).state;
            const prev = jobState.get(id);
            if (TERMINAL.has(prev)) {
              expect(now, `seed ${seed} step ${step}: terminal job ${id} left ${prev}`).to.equal(prev);
            } else {
              expect(NEXT[prev].has(now), `seed ${seed} step ${step}: illegal ${prev} → ${now}`).to.be.true;
            }
            jobState.set(id, now);
          }
          for (const [x, y] of pairs) {
            const key = `${x.address}>${y.address}`;
            const l = await jobs.links(x.address, y.address);
            const prev = linkVersion.get(key) ?? 0n;
            expect(l.version >= prev, `seed ${seed} step ${step}: link ${key} version ${prev} → ${l.version}`).to.be.true;
            expect(await jobs.revokedAtVersion(x.address, y.address) <= l.version).to.be.true;
            linkVersion.set(key, l.version);
          }
        }
        // Sanity: the sequence actually exercised the state machine.
        expect(ok).to.be.greaterThan(40);
        expect(jobIds.length).to.be.greaterThan(5);
        const final = await Promise.all(jobIds.map(async (id) => (await jobs.jobs(id)).state));
        expect(final.some((st) => st !== J.Open), "no job ever left Open").to.be.true;
      });
    }
  });

  // ── Fixed cross-language test vectors (Go: services/shared/pkg/chain) ─────────────
  describe("test vectors", function () {
    const FIXED_CHAIN_ID = 31337n;
    const FIXED_CONTRACT = "0x5FbDB2315678afecb367f032d93F642f64180aa3";
    const FIXED_FROM = "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266";
    const TOOLS = ["crm/musteri_ara", "hastane/randevu_sorgula"];
    const TOOLS_MESSY = ["hastane/randevu_sorgula", "crm/musteri_ara", "hastane/randevu_sorgula"];

    function buildVectors() {
      const job = (nonce) => ({
        chainId: FIXED_CHAIN_ID.toString(),
        contract: FIXED_CONTRACT,
        from: FIXED_FROM,
        nonce,
        preimage: jobIdPreimage(FIXED_CHAIN_ID, FIXED_CONTRACT, FIXED_FROM, nonce),
        jobIdHex: ethers.toBeHex(computeJobId(FIXED_CHAIN_ID, FIXED_CONTRACT, FIXED_FROM, nonce), 32),
        jobIdDec: computeJobId(FIXED_CHAIN_ID, FIXED_CONTRACT, FIXED_FROM, nonce).toString(),
      });
      return {
        _comment:
          "Generated by contracts/test/EmbassyJobs.jobs.test.js (UPDATE_VECTORS=1 npx hardhat test). " +
          "jobId = uint256(keccak256(abi.encode(uint256 chainId, address jobsContract, address from, uint64 nonce))). " +
          "scopeHash = keccak256(RFC 8785 JCS bytes of {\"tools\":[sorted, deduplicated],\"v\":1}).",
        jobId: [job(0), job(1)],
        scopeHash: [
          { tools: TOOLS, canonical: scopeCanonical(TOOLS), hash: scopeHash(TOOLS) },
          { tools: TOOLS_MESSY, canonical: scopeCanonical(TOOLS_MESSY), hash: scopeHash(TOOLS_MESSY) },
          { tools: [], canonical: scopeCanonical([]), hash: scopeHash([]) },
        ],
      };
    }

    it("matches contracts/test/vectors/embassy-vectors.json", async function () {
      const vectors = buildVectors();
      if (process.env.UPDATE_VECTORS) {
        fs.mkdirSync(path.dirname(VECTORS_FILE), { recursive: true });
        fs.writeFileSync(VECTORS_FILE, JSON.stringify(vectors, null, 2) + "\n");
      }
      const onDisk = JSON.parse(fs.readFileSync(VECTORS_FILE, "utf8"));
      expect(onDisk).to.deep.equal(vectors);
      console.log("      jobId(nonce 0):", vectors.jobId[0].jobIdHex);
      console.log("      jobId(nonce 1):", vectors.jobId[1].jobIdHex);
      console.log("      scope canonical:", vectors.scopeHash[0].canonical);
      console.log("      scopeHash      :", vectors.scopeHash[0].hash);
    });

    it("JCS canonical form is the exact expected byte string", async function () {
      expect(scopeCanonical(TOOLS)).to.equal('{"tools":["crm/musteri_ara","hastane/randevu_sorgula"],"v":1}');
      expect(scopeHash(TOOLS_MESSY)).to.equal(scopeHash(TOOLS));
    });

    it("the on-chain derivation equals the off-chain formula", async function () {
      for (let n = 0; n < 3; n++) {
        const expected = computeJobId(chainId, jobsAddr, A.address, n);
        expect(await jobs.connect(A).createJob.staticCall(B.address, 1, PAYLOAD, BLOB, SIZE)).to.equal(expected);
        await jobs.connect(A).createJob(B.address, 1, PAYLOAD, BLOB, SIZE);
      }
      expect(chainId).to.equal(FIXED_CHAIN_ID);
    });
  });
});
