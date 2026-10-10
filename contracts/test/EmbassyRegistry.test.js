const { expect } = require("chai");
const { ethers } = require("hardhat");
const { anyValue } = require("@nomicfoundation/hardhat-chai-matchers/withArgs");
const { h, ZERO } = require("./helpers/embassy");

describe("EmbassyRegistry", function () {
  let registry;
  let owner, nodeA, nodeB, stranger;

  const keyA = h("key-A");
  const endpoint = "https://a.example/blobs";
  const name = "Kurum A";

  beforeEach(async function () {
    [owner, nodeA, nodeB, stranger] = await ethers.getSigners();
    const Factory = await ethers.getContractFactory("EmbassyRegistry");
    registry = await Factory.deploy(owner.address);
    await registry.waitForDeployment();
  });

  describe("deployment", function () {
    it("sets the initial owner", async function () {
      expect(await registry.owner()).to.equal(owner.address);
      expect(await registry.paused()).to.be.false;
    });

    it("reverts with a zero initial owner", async function () {
      const Factory = await ethers.getContractFactory("EmbassyRegistry");
      await expect(Factory.deploy(ethers.ZeroAddress))
        .to.be.revertedWithCustomError(registry, "OwnableInvalidOwner")
        .withArgs(ethers.ZeroAddress);
    });

    it("transfers ownership in two steps", async function () {
      await registry.transferOwnership(nodeB.address);
      expect(await registry.owner()).to.equal(owner.address);
      expect(await registry.pendingOwner()).to.equal(nodeB.address);
      await registry.connect(nodeB).acceptOwnership();
      expect(await registry.owner()).to.equal(nodeB.address);
    });
  });

  describe("register", function () {
    it("registers a node with keyVersion 1", async function () {
      await expect(registry.connect(nodeA).register(keyA, endpoint, name))
        .to.emit(registry, "NodeRegistered")
        .withArgs(nodeA.address, keyA, 1, endpoint, name);
      const n = await registry.nodes(nodeA.address);
      expect(n.encPubKey).to.equal(keyA);
      expect(n.keyVersion).to.equal(1);
      expect(n.active).to.be.true;
      expect(n.keyCompromised).to.be.false;
      expect(n.updatedAt).to.be.gt(0);
      expect(n.blobEndpoint).to.equal(endpoint);
      expect(n.displayName).to.equal(name);
      expect(await registry.isActive(nodeA.address)).to.be.true;
      expect(await registry.keyVersionOf(nodeA.address)).to.equal(1);
    });

    it("reports unknown nodes as inactive with keyVersion 0", async function () {
      expect(await registry.isActive(stranger.address)).to.be.false;
      expect(await registry.keyVersionOf(stranger.address)).to.equal(0);
    });

    it("reverts when already active", async function () {
      await registry.connect(nodeA).register(keyA, endpoint, name);
      await expect(registry.connect(nodeA).register(keyA, endpoint, name))
        .to.be.revertedWithCustomError(registry, "NodeAlreadyActive");
    });

    it("reverts on a zero encryption key", async function () {
      await expect(registry.connect(nodeA).register(ZERO, endpoint, name))
        .to.be.revertedWithCustomError(registry, "ZeroEncKey");
    });

    it("enforces endpoint length 1..256 bytes", async function () {
      await expect(registry.connect(nodeA).register(keyA, "", name))
        .to.be.revertedWithCustomError(registry, "InvalidEndpoint");
      await expect(registry.connect(nodeA).register(keyA, "x".repeat(257), name))
        .to.be.revertedWithCustomError(registry, "InvalidEndpoint");
      await expect(registry.connect(nodeA).register(keyA, "x".repeat(256), name))
        .to.emit(registry, "NodeRegistered");
    });

    it("enforces display name length 1..64 bytes (bytes, not characters)", async function () {
      await expect(registry.connect(nodeA).register(keyA, endpoint, ""))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      await expect(registry.connect(nodeA).register(keyA, endpoint, "x".repeat(65)))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      // 33 × "ş" = 66 UTF-8 bytes
      await expect(registry.connect(nodeA).register(keyA, endpoint, "ş".repeat(33)))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      await expect(registry.connect(nodeA).register(keyA, endpoint, "x".repeat(64)))
        .to.emit(registry, "NodeRegistered");
    });

    it("accepts multibyte UTF-8 display names up to exactly 64 bytes", async function () {
      const n64 = "ğ".repeat(32);                                // 32 × 2 bytes = 64
      const n65 = "ğ".repeat(32) + "a";                          // 65 bytes
      const n64b = "€".repeat(21) + "a";                         // 21 × 3 + 1 = 64
      const n66 = "€".repeat(22);                                // 66 bytes
      expect(ethers.toUtf8Bytes(n64).length).to.equal(64);
      expect(ethers.toUtf8Bytes(n65).length).to.equal(65);
      expect(ethers.toUtf8Bytes(n64b).length).to.equal(64);
      await expect(registry.connect(nodeA).register(keyA, endpoint, n65))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      await expect(registry.connect(nodeA).register(keyA, endpoint, n66))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      await expect(registry.connect(nodeA).register(keyA, endpoint, n64))
        .to.emit(registry, "NodeRegistered");
      expect((await registry.nodes(nodeA.address)).displayName).to.equal(n64);
      await expect(registry.connect(nodeA).updateDisplayName(n64b)).to.emit(registry, "NodeUpdated");
      await expect(registry.connect(nodeA).updateDisplayName(n65))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
    });

    it("rejects ASCII control bytes (0x00–0x1F, 0x7F) in endpoint and display name", async function () {
      for (const c of ["\x00", "\x09", "\n", "\r", "\x1f", "\x7f"]) {
        await expect(registry.connect(nodeA).register(keyA, `https://a.example/${c}x`, name))
          .to.be.revertedWithCustomError(registry, "InvalidEndpoint");
        await expect(registry.connect(nodeA).register(keyA, endpoint, `Kurum${c}A`))
          .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      }
      // boundary bytes that are allowed: 0x20 (space), 0x7E (~) and non-ASCII
      await expect(registry.connect(nodeA).register(keyA, "https://a.example/~ x", "Kurum ~ Ş"))
        .to.emit(registry, "NodeRegistered");
    });

    it("is blocked while paused and allowed again after unpause", async function () {
      await registry.pause();
      await expect(registry.connect(nodeA).register(keyA, endpoint, name))
        .to.be.revertedWithCustomError(registry, "EnforcedPause");
      await registry.unpause();
      await expect(registry.connect(nodeA).register(keyA, endpoint, name))
        .to.emit(registry, "NodeRegistered");
    });
  });

  describe("rotateKey", function () {
    beforeEach(async function () {
      await registry.connect(nodeA).register(keyA, endpoint, name);
    });

    it("bumps keyVersion and records a normal rotation", async function () {
      const k2 = h("key-A-2");
      await expect(registry.connect(nodeA).rotateKey(k2, false))
        .to.emit(registry, "NodeKeyRotated")
        .withArgs(nodeA.address, k2, 2, false);
      const n = await registry.nodes(nodeA.address);
      expect(n.encPubKey).to.equal(k2);
      expect(n.keyVersion).to.equal(2);
      expect(n.keyCompromised).to.be.false;
    });

    it("records an emergency rotation", async function () {
      const k2 = h("key-A-2");
      await expect(registry.connect(nodeA).rotateKey(k2, true))
        .to.emit(registry, "NodeKeyRotated")
        .withArgs(nodeA.address, k2, 2, true);
      expect((await registry.nodes(nodeA.address)).keyCompromised).to.be.true;
    });

    it("reverts on a zero key", async function () {
      await expect(registry.connect(nodeA).rotateKey(ZERO, false))
        .to.be.revertedWithCustomError(registry, "ZeroEncKey");
    });

    it("reverts for unregistered and deregistered nodes", async function () {
      await expect(registry.connect(stranger).rotateKey(h("x"), false))
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
      await registry.connect(nodeA).deregister();
      await expect(registry.connect(nodeA).rotateKey(h("x"), false))
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
    });

    it("stays available while paused", async function () {
      await registry.pause();
      await expect(registry.connect(nodeA).rotateKey(h("key-A-2"), true))
        .to.emit(registry, "NodeKeyRotated");
    });
  });

  describe("updateEndpoint / updateDisplayName", function () {
    beforeEach(async function () {
      await registry.connect(nodeA).register(keyA, endpoint, name);
    });

    it("updates the endpoint and emits both fields", async function () {
      const ep2 = "https://a2.example/blobs";
      await expect(registry.connect(nodeA).updateEndpoint(ep2))
        .to.emit(registry, "NodeUpdated")
        .withArgs(nodeA.address, ep2, name);
      expect((await registry.nodes(nodeA.address)).blobEndpoint).to.equal(ep2);
    });

    it("updates the display name and emits both fields", async function () {
      await expect(registry.connect(nodeA).updateDisplayName("Kurum A2"))
        .to.emit(registry, "NodeUpdated")
        .withArgs(nodeA.address, endpoint, "Kurum A2");
      expect((await registry.nodes(nodeA.address)).displayName).to.equal("Kurum A2");
    });

    it("rejects control bytes on update", async function () {
      await expect(registry.connect(nodeA).updateEndpoint("https://a.example/\r\nX-Evil: 1"))
        .to.be.revertedWithCustomError(registry, "InvalidEndpoint");
      await expect(registry.connect(nodeA).updateEndpoint("https://a.example/\x7f"))
        .to.be.revertedWithCustomError(registry, "InvalidEndpoint");
      await expect(registry.connect(nodeA).updateDisplayName("A\x00"))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      await expect(registry.connect(nodeA).updateDisplayName("\x7fA"))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
    });

    it("validates lengths", async function () {
      await expect(registry.connect(nodeA).updateEndpoint(""))
        .to.be.revertedWithCustomError(registry, "InvalidEndpoint");
      await expect(registry.connect(nodeA).updateEndpoint("x".repeat(257)))
        .to.be.revertedWithCustomError(registry, "InvalidEndpoint");
      await expect(registry.connect(nodeA).updateDisplayName(""))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
      await expect(registry.connect(nodeA).updateDisplayName("x".repeat(65)))
        .to.be.revertedWithCustomError(registry, "InvalidDisplayName");
    });

    it("reverts for inactive nodes", async function () {
      await expect(registry.connect(stranger).updateEndpoint(endpoint))
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
      await expect(registry.connect(stranger).updateDisplayName(name))
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
    });

    it("stays available while paused", async function () {
      await registry.pause();
      await expect(registry.connect(nodeA).updateEndpoint("https://p.example")).to.emit(registry, "NodeUpdated");
      await expect(registry.connect(nodeA).updateDisplayName("P")).to.emit(registry, "NodeUpdated");
    });
  });

  describe("deregister", function () {
    beforeEach(async function () {
      await registry.connect(nodeA).register(keyA, endpoint, name);
    });

    it("deactivates but keeps keyVersion", async function () {
      await expect(registry.connect(nodeA).deregister())
        .to.emit(registry, "NodeDeregistered")
        .withArgs(nodeA.address);
      expect(await registry.isActive(nodeA.address)).to.be.false;
      expect(await registry.keyVersionOf(nodeA.address)).to.equal(1);
    });

    it("reverts when not active", async function () {
      await registry.connect(nodeA).deregister();
      await expect(registry.connect(nodeA).deregister())
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
    });

    it("stays available while paused", async function () {
      await registry.pause();
      await expect(registry.connect(nodeA).deregister()).to.emit(registry, "NodeDeregistered");
    });

    it("never resets keyVersion across deregister/register", async function () {
      await registry.connect(nodeA).rotateKey(h("k2"), true);            // v2, compromised
      await registry.connect(nodeA).deregister();
      await expect(registry.connect(nodeA).register(h("k3"), endpoint, name))
        .to.emit(registry, "NodeRegistered")
        .withArgs(nodeA.address, h("k3"), 3, endpoint, name);
      const n = await registry.nodes(nodeA.address);
      expect(n.keyVersion).to.equal(3);
      expect(n.keyCompromised).to.be.false;                               // cleared by fresh key
      expect(n.active).to.be.true;
    });
  });

  describe("renounceOwnership", function () {
    it("always reverts RenounceDisabled (owner, stranger, while paused)", async function () {
      await expect(registry.renounceOwnership()).to.be.revertedWithCustomError(registry, "RenounceDisabled");
      await expect(registry.connect(stranger).renounceOwnership())
        .to.be.revertedWithCustomError(registry, "RenounceDisabled");
      await registry.pause();
      await expect(registry.renounceOwnership()).to.be.revertedWithCustomError(registry, "RenounceDisabled");
      expect(await registry.owner()).to.equal(owner.address);
      await registry.unpause();
      expect(await registry.paused()).to.be.false;
    });

    it("after a two-step transfer the new owner can pause/unpause but not renounce", async function () {
      await registry.transferOwnership(nodeB.address);
      await registry.connect(nodeB).acceptOwnership();
      await expect(registry.pause()).to.be.revertedWithCustomError(registry, "OwnableUnauthorizedAccount");
      await registry.connect(nodeB).pause();
      expect(await registry.paused()).to.be.true;
      await expect(registry.connect(nodeB).renounceOwnership())
        .to.be.revertedWithCustomError(registry, "RenounceDisabled");
      await registry.connect(nodeB).unpause();
      expect(await registry.paused()).to.be.false;
    });
  });

  describe("pause access control", function () {
    it("only the owner can pause/unpause", async function () {
      await expect(registry.connect(stranger).pause())
        .to.be.revertedWithCustomError(registry, "OwnableUnauthorizedAccount")
        .withArgs(stranger.address);
      await registry.pause();
      await expect(registry.connect(stranger).unpause())
        .to.be.revertedWithCustomError(registry, "OwnableUnauthorizedAccount")
        .withArgs(stranger.address);
      await expect(registry.unpause()).to.emit(registry, "Unpaused").withArgs(anyValue);
    });

    it("the owner has no power over node records", async function () {
      await registry.connect(nodeA).register(keyA, endpoint, name);
      // The owner acting on its own behalf touches only its own (empty) record.
      await expect(registry.connect(owner).deregister())
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
      expect(await registry.isActive(nodeA.address)).to.be.true;
    });
  });
});
