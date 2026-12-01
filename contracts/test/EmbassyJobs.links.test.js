const { expect } = require("chai");
const { ethers } = require("hardhat");
const { h, ZERO, FAR, deployEmbassy, registerNode, activateLink, registerAs, ownerFor, signFreeze } = require("./helpers/embassy");

// LinkState { None, Active, Revoked } · Pending { None, Proposed, Countered }
const S = { None: 0n, Active: 1n, Revoked: 2n };
const P = { None: 0n, Proposed: 1n, Countered: 2n };

describe("EmbassyJobs — links", function () {
  let registry, jobs;
  let owner, A, B, C, stranger;

  const H1 = h("scope-1");
  const H2 = h("scope-2");
  const G1 = h("grant-1");

  async function link(from, to) {
    return jobs.links(from.address, to.address);
  }

  async function freeze(node) {
    const sig = await signFreeze(registry, ownerFor(node), node.address);
    await registry.freezeNode(node.address, FAR, sig);
  }

  beforeEach(async function () {
    [owner, A, B, C, stranger] = await ethers.getSigners();
    ({ registry, jobs } = await deployEmbassy(owner));
    await registerNode(registry, A, "A");
    await registerNode(registry, B, "B");
    await registerNode(registry, C, "C");
  });

  describe("deployment", function () {
    it("stores the immutable registry and owner", async function () {
      expect(await jobs.registry()).to.equal(await registry.getAddress());
      expect(await jobs.owner()).to.equal(owner.address);
    });

    it("rejects a zero registry", async function () {
      const Jobs = await ethers.getContractFactory("EmbassyJobs");
      await expect(Jobs.deploy(ethers.ZeroAddress, owner.address))
        .to.be.revertedWithCustomError(jobs, "ZeroAddress");
    });

    it("rejects a registry address without code (EOA) with NotAContract", async function () {
      const Jobs = await ethers.getContractFactory("EmbassyJobs");
      await expect(Jobs.deploy(stranger.address, owner.address))
        .to.be.revertedWithCustomError(jobs, "NotAContract").withArgs(stranger.address);
    });

    it("rejects a zero owner", async function () {
      const Jobs = await ethers.getContractFactory("EmbassyJobs");
      await expect(Jobs.deploy(await registry.getAddress(), ethers.ZeroAddress))
        .to.be.revertedWithCustomError(jobs, "OwnableInvalidOwner");
    });

    it("only the owner can pause/unpause", async function () {
      await expect(jobs.connect(stranger).pause())
        .to.be.revertedWithCustomError(jobs, "OwnableUnauthorizedAccount")
        .withArgs(stranger.address);
      await jobs.pause();
      await expect(jobs.connect(stranger).unpause())
        .to.be.revertedWithCustomError(jobs, "OwnableUnauthorizedAccount");
      await jobs.unpause();
      expect(await jobs.paused()).to.be.false;
    });
  });

  describe("renounceOwnership", function () {
    it("always reverts RenounceDisabled (owner, stranger, while paused)", async function () {
      await expect(jobs.renounceOwnership()).to.be.revertedWithCustomError(jobs, "RenounceDisabled");
      await expect(jobs.connect(stranger).renounceOwnership())
        .to.be.revertedWithCustomError(jobs, "RenounceDisabled");
      await jobs.pause();
      await expect(jobs.renounceOwnership()).to.be.revertedWithCustomError(jobs, "RenounceDisabled");
      expect(await jobs.owner()).to.equal(owner.address);
      await jobs.unpause();                                               // still unpausable
      expect(await jobs.paused()).to.be.false;
    });

    it("a two-step ownership transfer still works and the new owner can pause/unpause", async function () {
      await jobs.transferOwnership(stranger.address);
      expect(await jobs.owner()).to.equal(owner.address);
      await jobs.connect(stranger).acceptOwnership();
      expect(await jobs.owner()).to.equal(stranger.address);
      await expect(jobs.pause()).to.be.revertedWithCustomError(jobs, "OwnableUnauthorizedAccount");
      await jobs.connect(stranger).pause();
      expect(await jobs.paused()).to.be.true;
      await expect(jobs.connect(stranger).renounceOwnership())
        .to.be.revertedWithCustomError(jobs, "RenounceDisabled");
      await jobs.connect(stranger).unpause();
      expect(await jobs.paused()).to.be.false;
    });
  });

  describe("registry pause is independent", function () {
    it("pausing the registry does not block link negotiation, jobs or closing paths", async function () {
      await registry.pause();
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, H2);
      await jobs.connect(A).acceptCounter(B.address, H2);
      await jobs.connect(B).setGrant(A.address, G1);
      await activateLink(jobs, C, B, H1);
      const kv = await registry.keyVersionOf(B.address);
      await expect(jobs.connect(A).createJob(B.address, kv, h("p"), h("b"), 1)).to.emit(jobs, "JobCreated");
      expect(await jobs.paused()).to.be.false;
      await expect(jobs.connect(B).revokeLink(C.address, B.address)).to.emit(jobs, "LinkRevoked");
      // ...while new registrations really are blocked
      await expect(registerAs(registry, stranger, h("s"), "https://s", "S"))
        .to.be.revertedWithCustomError(registry, "EnforcedPause");
    });
  });

  describe("proposeLink", function () {
    it("sets (·, Proposed) and emits", async function () {
      await expect(jobs.connect(A).proposeLink(B.address, H1))
        .to.emit(jobs, "LinkProposed").withArgs(A.address, B.address, H1);
      const l = await link(A, B);
      expect(l.state).to.equal(S.None);
      expect(l.pending).to.equal(P.Proposed);
      expect(l.pendingScopeHash).to.equal(H1);
      expect(l.version).to.equal(0);
    });

    it("rejects zero address, self link and zero scope", async function () {
      await expect(jobs.connect(A).proposeLink(ethers.ZeroAddress, H1))
        .to.be.revertedWithCustomError(jobs, "ZeroAddress");
      await expect(jobs.connect(A).proposeLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "SelfLink");
      await expect(jobs.connect(A).proposeLink(B.address, ZERO))
        .to.be.revertedWithCustomError(jobs, "ZeroScopeHash");
    });

    it("requires both nodes to be active", async function () {
      await expect(jobs.connect(stranger).proposeLink(B.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(stranger.address);
      await expect(jobs.connect(A).proposeLink(stranger.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(stranger.address);
    });

    it("overwrites a previous proposal and a counter", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(A).proposeLink(B.address, H2);
      expect((await link(A, B)).pendingScopeHash).to.equal(H2);
      await jobs.connect(B).counterLink(A.address, H1);
      await jobs.connect(A).proposeLink(B.address, H2);
      const l = await link(A, B);
      expect(l.pending).to.equal(P.Proposed);
      expect(l.pendingScopeHash).to.equal(H2);
    });

    it("is blocked while paused", async function () {
      await jobs.pause();
      await expect(jobs.connect(A).proposeLink(B.address, H1))
        .to.be.revertedWithCustomError(jobs, "EnforcedPause");
    });

    it("links are directional", async function () {
      await activateLink(jobs, A, B, H1);
      const back = await link(B, A);
      expect(back.state).to.equal(S.None);
      expect(back.pending).to.equal(P.None);
    });
  });

  describe("acceptLink", function () {
    beforeEach(async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
    });

    it("activates with version 1", async function () {
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.emit(jobs, "LinkActivated").withArgs(A.address, B.address, H1, 1);
      const l = await link(A, B);
      expect(l.state).to.equal(S.Active);
      expect(l.pending).to.equal(P.None);
      expect(l.version).to.equal(1);
      expect(l.agreedScopeHash).to.equal(H1);
      expect(l.pendingScopeHash).to.equal(ZERO);
    });

    it("reverts with ScopeMismatch on the wrong expected hash", async function () {
      await expect(jobs.connect(B).acceptLink(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "ScopeMismatch").withArgs(H2, H1);
    });

    it("requires a Proposed pending (not None, not Countered)", async function () {
      await expect(jobs.connect(B).acceptLink(C.address, H1))
        .to.be.revertedWithCustomError(jobs, "NotProposed");
      await jobs.connect(B).counterLink(A.address, H2);
      await expect(jobs.connect(B).acceptLink(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "NotProposed");
    });

    it("only the recipient can accept (A cannot accept its own proposal)", async function () {
      // links[B][A] has no proposal → NotProposed
      await expect(jobs.connect(A).acceptLink(B.address, H1))
        .to.be.revertedWithCustomError(jobs, "NotProposed");
      await expect(jobs.connect(C).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "NotProposed");
    });

    it("requires both nodes still active", async function () {
      await registry.connect(A).deregister();
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
      await registerAs(registry, A, h("kA2"), "https://a", "A");
      await registry.connect(B).deregister();
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("is blocked while paused", async function () {
      await jobs.pause();
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "EnforcedPause");
    });

    it("front-run: A swaps the proposal before B's accept lands → ScopeMismatch", async function () {
      // B reviewed H1 and signs acceptLink(A, H1); A's re-proposal with H2 is mined first.
      await ethers.provider.send("evm_setAutomine", [false]);
      try {
        const frontRun = await jobs.connect(A).proposeLink(B.address, H2, { gasPrice: 10n ** 11n });
        const victim = await jobs.connect(B).acceptLink(A.address, H1, { gasLimit: 300000, gasPrice: 10n ** 9n });
        await ethers.provider.send("evm_mine", []);
        expect((await frontRun.wait()).status).to.equal(1);
        expect((await ethers.provider.getTransactionReceipt(victim.hash)).status).to.equal(0);
      } finally {
        await ethers.provider.send("evm_setAutomine", [true]);
      }
      const l = await link(A, B);
      expect(l.state).to.equal(S.None);              // nothing was agreed
      expect(l.pendingScopeHash).to.equal(H2);
      // The revert reason is ScopeMismatch(expected=H1, actual=H2):
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "ScopeMismatch").withArgs(H1, H2);
    });
  });

  describe("counterLink / acceptCounter", function () {
    beforeEach(async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
    });

    it("B counters, A accepts the counter", async function () {
      await expect(jobs.connect(B).counterLink(A.address, H2))
        .to.emit(jobs, "LinkCountered").withArgs(A.address, B.address, H2);
      let l = await link(A, B);
      expect(l.pending).to.equal(P.Countered);
      expect(l.pendingScopeHash).to.equal(H2);

      await expect(jobs.connect(A).acceptCounter(B.address, H2))
        .to.emit(jobs, "LinkActivated").withArgs(A.address, B.address, H2, 1);
      l = await link(A, B);
      expect(l.state).to.equal(S.Active);
      expect(l.pending).to.equal(P.None);
      expect(l.agreedScopeHash).to.equal(H2);
    });

    it("counterLink requires Proposed, non-zero scope, active nodes, not paused", async function () {
      await expect(jobs.connect(C).counterLink(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "NotProposed");
      await expect(jobs.connect(B).counterLink(A.address, ZERO))
        .to.be.revertedWithCustomError(jobs, "ZeroScopeHash");
      await registry.connect(A).deregister();
      await expect(jobs.connect(B).counterLink(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
      await registerAs(registry, A, h("kA2"), "https://a", "A");
      await jobs.pause();
      await expect(jobs.connect(B).counterLink(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "EnforcedPause");
    });

    it("B cannot counter its own counter", async function () {
      await jobs.connect(B).counterLink(A.address, H2);
      await expect(jobs.connect(B).counterLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "NotProposed");
    });

    it("acceptCounter requires Countered", async function () {
      await expect(jobs.connect(A).acceptCounter(B.address, H1))
        .to.be.revertedWithCustomError(jobs, "NotCountered");
      // B cannot "accept counter" on the reverse link either
      await jobs.connect(B).counterLink(A.address, H2);
      await expect(jobs.connect(B).acceptCounter(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "NotCountered");
    });

    it("acceptCounter enforces ScopeMismatch, active nodes and pause", async function () {
      await jobs.connect(B).counterLink(A.address, H2);
      await expect(jobs.connect(A).acceptCounter(B.address, H1))
        .to.be.revertedWithCustomError(jobs, "ScopeMismatch").withArgs(H1, H2);
      await registry.connect(B).deregister();
      await expect(jobs.connect(A).acceptCounter(B.address, H2))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
      await registerAs(registry, B, h("kB2"), "https://b", "B");
      await jobs.pause();
      await expect(jobs.connect(A).acceptCounter(B.address, H2))
        .to.be.revertedWithCustomError(jobs, "EnforcedPause");
    });

    it("A re-proposing invalidates B's counter (acceptCounter → NotCountered)", async function () {
      await jobs.connect(B).counterLink(A.address, H2);
      await jobs.connect(A).proposeLink(B.address, H1);
      await expect(jobs.connect(A).acceptCounter(B.address, H2))
        .to.be.revertedWithCustomError(jobs, "NotCountered");
    });
  });

  describe("rejectLink", function () {
    it("B rejects a Proposed; non-parties may not", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await expect(jobs.connect(stranger).rejectLink(A.address, B.address))
        .to.be.revertedWithCustomError(jobs, "NotAuthorized");
      await expect(jobs.connect(C).rejectLink(A.address, B.address))
        .to.be.revertedWithCustomError(jobs, "NotAuthorized");
      await expect(jobs.connect(B).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, B.address);
      const l = await link(A, B);
      expect(l.pending).to.equal(P.None);
      expect(l.pendingScopeHash).to.equal(ZERO);
      expect(l.state).to.equal(S.None);
    });

    it("A withdraws its own Proposed", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await expect(jobs.connect(A).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, A.address);
      const l = await link(A, B);
      expect(l.pending).to.equal(P.None);
      expect(l.pendingScopeHash).to.equal(ZERO);
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "NotProposed");
    });

    it("A rejects a Countered; non-parties may not", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, H2);
      await expect(jobs.connect(stranger).rejectLink(A.address, B.address))
        .to.be.revertedWithCustomError(jobs, "NotAuthorized");
      await expect(jobs.connect(A).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, A.address);
      expect((await link(A, B)).pending).to.equal(P.None);
    });

    it("B withdraws its own Countered", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, H2);
      await expect(jobs.connect(B).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, B.address);
      const l = await link(A, B);
      expect(l.pending).to.equal(P.None);
      expect(l.pendingScopeHash).to.equal(ZERO);
      await expect(jobs.connect(A).acceptCounter(B.address, H2))
        .to.be.revertedWithCustomError(jobs, "NotCountered");
    });

    it("withdrawing a stale proposal / counter on an Active link keeps the agreement", async function () {
      await activateLink(jobs, A, B, H1);                                 // v1
      // A's stale renegotiation proposal, withdrawn by A
      await jobs.connect(A).proposeLink(B.address, H2);
      await jobs.connect(A).rejectLink(A.address, B.address);
      let l = await link(A, B);
      expect(l.state).to.equal(S.Active);
      expect(l.pending).to.equal(P.None);
      expect(l.agreedScopeHash).to.equal(H1);
      expect(l.version).to.equal(1);
      // B's stale counter, withdrawn by B (even while paused)
      await jobs.connect(A).proposeLink(B.address, H2);
      await jobs.connect(B).counterLink(A.address, h("scope-3"));
      await jobs.pause();
      await expect(jobs.connect(B).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, B.address);
      l = await link(A, B);
      expect(l.state).to.equal(S.Active);
      expect(l.pending).to.equal(P.None);
      expect(l.pendingScopeHash).to.equal(ZERO);
      expect(l.agreedScopeHash).to.equal(H1);
      expect(l.version).to.equal(1);
    });

    it("reverts with nothing pending", async function () {
      await expect(jobs.connect(B).rejectLink(A.address, B.address))
        .to.be.revertedWithCustomError(jobs, "NoPendingProposal");
    });

    it("keeps an Active agreement in force when a renegotiation is rejected", async function () {
      await activateLink(jobs, A, B, H1);
      await jobs.connect(A).proposeLink(B.address, H2);
      let l = await link(A, B);
      expect(l.state).to.equal(S.Active);           // old agreement still in force
      expect(l.agreedScopeHash).to.equal(H1);
      await jobs.connect(B).rejectLink(A.address, B.address);
      l = await link(A, B);
      expect(l.state).to.equal(S.Active);
      expect(l.agreedScopeHash).to.equal(H1);
      expect(l.version).to.equal(1);
    });

    it("stays available while paused", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.pause();
      await expect(jobs.connect(B).rejectLink(A.address, B.address)).to.emit(jobs, "LinkRejected");
    });
  });

  describe("renegotiation", function () {
    it("keeps B's grant across a renegotiation (grant is not cleared on activation)", async function () {
      await activateLink(jobs, A, B, H1);                                 // v1
      await jobs.connect(B).setGrant(A.address, G1);                      // v2
      await jobs.connect(A).proposeLink(B.address, H2);
      await jobs.connect(B).acceptLink(A.address, H2);                    // v3
      let l = await link(A, B);
      expect(l.agreedScopeHash).to.equal(H2);
      expect(l.grantScopeHash).to.equal(G1);
      expect(l.version).to.equal(3);
      // also via the counter path
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, h("scope-3"));
      await jobs.connect(A).acceptCounter(B.address, h("scope-3"));       // v4
      l = await link(A, B);
      expect(l.grantScopeHash).to.equal(G1);
      expect(l.version).to.equal(4);
    });

    it("accepting a new proposal on an Active link bumps the version", async function () {
      await activateLink(jobs, A, B, H1);
      await jobs.connect(A).proposeLink(B.address, H2);
      await expect(jobs.connect(B).acceptLink(A.address, H2))
        .to.emit(jobs, "LinkActivated").withArgs(A.address, B.address, H2, 2);
      const l = await link(A, B);
      expect(l.agreedScopeHash).to.equal(H2);
      expect(l.version).to.equal(2);
    });
  });

  describe("setGrant", function () {
    it("requires an Active link and only acts on links[from][msg.sender]", async function () {
      await expect(jobs.connect(B).setGrant(A.address, G1))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
      await activateLink(jobs, A, B, H1);
      // A calling setGrant(B) addresses links[B][A], which does not exist
      await expect(jobs.connect(A).setGrant(B.address, G1))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
    });

    it("sets and clears the grant, bumping the version each time", async function () {
      await activateLink(jobs, A, B, H1);
      await expect(jobs.connect(B).setGrant(A.address, G1))
        .to.emit(jobs, "LinkGrantSet").withArgs(A.address, B.address, G1, 2);
      expect((await link(A, B)).grantScopeHash).to.equal(G1);
      await expect(jobs.connect(B).setGrant(A.address, ZERO))
        .to.emit(jobs, "LinkGrantSet").withArgs(A.address, B.address, ZERO, 3);
      const l = await link(A, B);
      expect(l.grantScopeHash).to.equal(ZERO);
      expect(l.agreedScopeHash).to.equal(H1);
    });

    it("stays available while paused", async function () {
      await activateLink(jobs, A, B, H1);
      await jobs.pause();
      await expect(jobs.connect(B).setGrant(A.address, G1)).to.emit(jobs, "LinkGrantSet");
    });

    it("reverts on a revoked link", async function () {
      await activateLink(jobs, A, B, H1);
      await jobs.connect(A).revokeLink(A.address, B.address);
      await expect(jobs.connect(B).setGrant(A.address, G1))
        .to.be.revertedWithCustomError(jobs, "LinkNotActive");
    });
  });

  describe("revokeLink", function () {
    it("A revokes an Active link: (Revoked, None), grant cleared, version++", async function () {
      await activateLink(jobs, A, B, H1);
      await jobs.connect(B).setGrant(A.address, G1);                      // v2
      await jobs.connect(A).proposeLink(B.address, H2);                   // pending too
      await expect(jobs.connect(A).revokeLink(A.address, B.address))
        .to.emit(jobs, "LinkRevoked").withArgs(A.address, B.address, A.address, 3);
      const l = await link(A, B);
      expect(l.state).to.equal(S.Revoked);
      expect(l.pending).to.equal(P.None);
      expect(l.pendingScopeHash).to.equal(ZERO);
      expect(l.grantScopeHash).to.equal(ZERO);
      expect(l.version).to.equal(3);
    });

    it("B can revoke too", async function () {
      await activateLink(jobs, A, B, H1);
      await expect(jobs.connect(B).revokeLink(A.address, B.address))
        .to.emit(jobs, "LinkRevoked").withArgs(A.address, B.address, B.address, 2);
    });

    it("revoking a pending-only link does not bump the version", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await expect(jobs.connect(B).revokeLink(A.address, B.address))
        .to.emit(jobs, "LinkRevoked").withArgs(A.address, B.address, B.address, 0);
      const l = await link(A, B);
      expect(l.state).to.equal(S.Revoked);
      expect(l.version).to.equal(0);
    });

    it("only parties can revoke", async function () {
      await activateLink(jobs, A, B, H1);
      await expect(jobs.connect(C).revokeLink(A.address, B.address))
        .to.be.revertedWithCustomError(jobs, "NotAuthorized");
    });

    it("reverts with nothing to revoke (None / already Revoked)", async function () {
      await expect(jobs.connect(A).revokeLink(A.address, B.address))
        .to.be.revertedWithCustomError(jobs, "NothingToRevoke");
      await activateLink(jobs, A, B, H1);
      await jobs.connect(A).revokeLink(A.address, B.address);
      await expect(jobs.connect(B).revokeLink(A.address, B.address))
        .to.be.revertedWithCustomError(jobs, "NothingToRevoke");
    });

    it("a revoked link can be re-proposed and re-activated; version continues", async function () {
      await activateLink(jobs, A, B, H1);                                 // v1
      await jobs.connect(A).revokeLink(A.address, B.address);             // v2
      await jobs.connect(A).proposeLink(B.address, H2);
      expect((await link(A, B)).state).to.equal(S.Revoked);
      await expect(jobs.connect(B).acceptLink(A.address, H2))
        .to.emit(jobs, "LinkActivated").withArgs(A.address, B.address, H2, 3);
    });

    it("records revokedAtVersion only when an agreement was in force", async function () {
      expect(await jobs.revokedAtVersion(A.address, B.address)).to.equal(0);
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(A).revokeLink(A.address, B.address);             // pending-only
      expect(await jobs.revokedAtVersion(A.address, B.address)).to.equal(0);
      await activateLink(jobs, A, B, H1);                                 // v1
      await jobs.connect(B).setGrant(A.address, G1);                      // v2
      await jobs.connect(B).revokeLink(A.address, B.address);             // v3
      expect(await jobs.revokedAtVersion(A.address, B.address)).to.equal(3);
      expect(await jobs.revokedAtVersion(B.address, A.address)).to.equal(0);
    });

    it("stays available while paused", async function () {
      await activateLink(jobs, A, B, H1);
      await jobs.pause();
      await expect(jobs.connect(A).revokeLink(A.address, B.address)).to.emit(jobs, "LinkRevoked");
    });
  });

  describe("freezeNode (F-CHN-07)", function () {
    it("proposeLink reverts NodeInactive when initiator is frozen", async function () {
      await freeze(A);
      await expect(jobs.connect(A).proposeLink(B.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
    });

    it("proposeLink reverts NodeInactive when counterparty is frozen", async function () {
      await freeze(B);
      await expect(jobs.connect(A).proposeLink(B.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("acceptLink reverts NodeInactive when proposer is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await freeze(A);
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
    });

    it("acceptLink reverts NodeInactive when recipient is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await freeze(B);
      await expect(jobs.connect(B).acceptLink(A.address, H1))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("counterLink reverts NodeInactive when proposer is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await freeze(A);
      await expect(jobs.connect(B).counterLink(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
    });

    it("counterLink reverts NodeInactive when recipient is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await freeze(B);
      await expect(jobs.connect(B).counterLink(A.address, H2))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("acceptCounter reverts NodeInactive when initiator is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, H2);
      await freeze(A);
      await expect(jobs.connect(A).acceptCounter(B.address, H2))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(A.address);
    });

    it("acceptCounter reverts NodeInactive when counterparty is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, H2);
      await freeze(B);
      await expect(jobs.connect(A).acceptCounter(B.address, H2))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(B.address);
    });

    it("Proposed link can still be closed via rejectLink after initiator is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await freeze(A);
      await expect(jobs.connect(B).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, B.address);
      expect((await link(A, B)).pending).to.equal(P.None);
    });

    it("Proposed link can still be closed via rejectLink after counterparty is frozen", async function () {
      await jobs.connect(A).proposeLink(C.address, H1);
      await freeze(C);
      await expect(jobs.connect(A).rejectLink(A.address, C.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, C.address, A.address);
      expect((await link(A, C)).pending).to.equal(P.None);
    });

    it("Countered link can still be closed via rejectLink after initiator is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, H2);
      await freeze(A);
      await expect(jobs.connect(B).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, B.address);
      expect((await link(A, B)).pending).to.equal(P.None);
    });

    it("Countered link can still be closed via rejectLink after counterparty is frozen", async function () {
      await jobs.connect(A).proposeLink(B.address, H1);
      await jobs.connect(B).counterLink(A.address, H2);
      await freeze(B);
      await expect(jobs.connect(A).rejectLink(A.address, B.address))
        .to.emit(jobs, "LinkRejected").withArgs(A.address, B.address, A.address);
      expect((await link(A, B)).pending).to.equal(P.None);
    });

    it("Active link can still have grants cleared and be revoked by the frozen node", async function () {
      await activateLink(jobs, A, B, H1);
      await jobs.connect(B).setGrant(A.address, G1);
      await freeze(A);
      await expect(jobs.connect(B).setGrant(A.address, ZERO))
        .to.emit(jobs, "LinkGrantSet").withArgs(A.address, B.address, ZERO, 3);
      await expect(jobs.connect(A).revokeLink(A.address, B.address))
        .to.emit(jobs, "LinkRevoked").withArgs(A.address, B.address, A.address, 4);
      expect((await link(A, B)).state).to.equal(S.Revoked);
    });

    it("Active link can still have grants cleared and be revoked by the active counterparty", async function () {
      await activateLink(jobs, B, C, H1);
      await jobs.connect(C).setGrant(B.address, G1);
      await freeze(C);
      await expect(jobs.connect(C).setGrant(B.address, ZERO))
        .to.emit(jobs, "LinkGrantSet").withArgs(B.address, C.address, ZERO, 3);
      await expect(jobs.connect(B).revokeLink(B.address, C.address))
        .to.emit(jobs, "LinkRevoked").withArgs(B.address, C.address, B.address, 4);
      expect((await link(B, C)).state).to.equal(S.Revoked);
    });
  });
});
