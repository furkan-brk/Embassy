// EmbassyRegistry v2 — owner binding, officers, freeze (ADR-K01 / ADR-K02, F-CHN-01).
const { expect } = require("chai");
const { ethers } = require("hardhat");
const { time } = require("@nomicfoundation/hardhat-network-helpers");
const {
  h, FAR, ownerFor, registryDomain, REGISTRY_TYPES,
  signRegister, signSetOfficer, signFreeze, registerAs, addOfficer,
} = require("./helpers/embassy");

const SECP256K1_N = BigInt("0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141");

/** Flip a valid signature to its high-s twin (same signer under plain ecrecover). */
function malleate(sig) {
  const s = ethers.Signature.from(sig);
  const highS = SECP256K1_N - BigInt(s.s);
  const v = s.v === 27 ? 28 : 27;
  return ethers.concat([s.r, ethers.toBeHex(highS, 32), ethers.toBeHex(v, 1)]);
}

describe("EmbassyRegistry v2", function () {
  let registry, admin, nodeA, nodeB, officer1, stranger, ownerA;
  const keyA = h("key-A");

  beforeEach(async function () {
    [admin, nodeA, nodeB, officer1, stranger] = await ethers.getSigners();
    const Factory = await ethers.getContractFactory("EmbassyRegistry");
    registry = await Factory.deploy(admin.address);
    await registry.waitForDeployment();
    ownerA = ownerFor(nodeA);
  });

  describe("EIP-712 domain", function () {
    it("is EmbassyRegistry / 2 on this chain and contract", async function () {
      const domain = await registryDomain(registry);
      expect(await registry.domainSeparator()).to.equal(ethers.TypedDataEncoder.hashDomain(domain));
      const [, name, version, chainId, verifying] = await registry.eip712Domain();
      expect([name, version, chainId, verifying]).to.deep.equal(
        ["EmbassyRegistry", "2", domain.chainId, domain.verifyingContract]);
    });

    it("type hashes match the ADR strings", async function () {
      const enc = (t) => ethers.keccak256(ethers.toUtf8Bytes(ethers.TypedDataEncoder.from({ [t]: REGISTRY_TYPES[t] }).encodeType(t)));
      expect(await registry.REGISTER_NODE_TYPEHASH()).to.equal(enc("RegisterNode"));
      expect(await registry.SET_OFFICER_TYPEHASH()).to.equal(enc("SetOfficer"));
      expect(await registry.FREEZE_NODE_TYPEHASH()).to.equal(enc("FreezeNode"));
      expect(await registry.REGISTER_NODE_TYPEHASH()).to.equal(ethers.keccak256(ethers.toUtf8Bytes(
        "RegisterNode(address node,address owner,bytes32 encPubKey,uint256 nonce,uint256 deadline)")));
    });
  });

  describe("register with owner signature", function () {
    it("binds the owner, consumes the nonce and emits NodeOwnerBound", async function () {
      await expect(registerAs(registry, nodeA, keyA, "https://a", "A"))
        .to.emit(registry, "NodeOwnerBound").withArgs(nodeA.address, ownerA.address)
        .and.to.emit(registry, "NodeRegistered");
      expect(await registry.ownerOf(nodeA.address)).to.equal(ownerA.address);
      expect(await registry.ownerNonce(nodeA.address)).to.equal(1n);
    });

    it("rejects a zero owner and owner == operator", async function () {
      const sig = await signRegister(registry, ownerA, nodeA, keyA);
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ethers.ZeroAddress, FAR, sig))
        .to.be.revertedWithCustomError(registry, "ZeroOwner");
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", nodeA.address, FAR, sig))
        .to.be.revertedWithCustomError(registry, "OwnerIsOperator");
    });

    it("rejects a signature by anyone but the named owner", async function () {
      const sig = await signRegister(registry, stranger, nodeA, keyA); // stranger signs, claims ownerA
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
    });

    it("binds the signature to node, key, nonce and contract", async function () {
      const sig = await signRegister(registry, ownerA, nodeA, keyA);
      // another node replays A's signature
      await expect(registry.connect(nodeB).register(keyA, "https://b", "B", ownerA.address, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      // a different key than the one signed
      await expect(registry.connect(nodeA).register(h("other"), "https://a", "A", ownerA.address, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      // a wrong nonce
      const sig5 = await signRegister(registry, ownerA, nodeA, keyA, FAR, 5n);
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, FAR, sig5))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      // a signature for another deployment
      const other = await (await ethers.getContractFactory("EmbassyRegistry")).deploy(admin.address);
      const sigOther = await signRegister(other, ownerA, nodeA, keyA);
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, FAR, sigOther))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
    });

    it("rejects an expired deadline and accepts deadline == now", async function () {
      const now = BigInt(await time.latest());
      const sigOld = await signRegister(registry, ownerA, nodeA, keyA, now - 1n);
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, now - 1n, sigOld))
        .to.be.revertedWithCustomError(registry, "SignatureExpired");
      const deadline = now + 10n;
      const sig = await signRegister(registry, ownerA, nodeA, keyA, deadline);
      await time.setNextBlockTimestamp(deadline);
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, deadline, sig))
        .to.emit(registry, "NodeRegistered");
    });

    it("rejects malformed and high-s signatures", async function () {
      const sig = await signRegister(registry, ownerA, nodeA, keyA);
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, FAR, "0x1234"))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, FAR, malleate(sig)))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
    });

    it("a used signature cannot be replayed after deregister", async function () {
      const sig = await signRegister(registry, ownerA, nodeA, keyA);
      await registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, FAR, sig);
      await registry.connect(nodeA).deregister();
      await expect(registry.connect(nodeA).register(keyA, "https://a", "A", ownerA.address, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
    });

    it("keeps the bound owner: re-registration with another owner fails", async function () {
      await registerAs(registry, nodeA, keyA, "https://a", "A");
      await registry.connect(nodeA).deregister();
      const thief = ethers.Wallet.createRandom();
      await expect(registerAs(registry, nodeA, h("k2"), "https://a", "A", thief))
        .to.be.revertedWithCustomError(registry, "OwnerMismatch");
      await expect(registerAs(registry, nodeA, h("k2"), "https://a", "A")).to.emit(registry, "NodeRegistered");
      expect(await registry.keyVersionOf(nodeA.address)).to.equal(2n);
    });

    it("the owner wallet cannot edit the node record", async function () {
      await registerAs(registry, nodeA, keyA, "https://a", "A");
      const ownerSigner = ownerA.connect(ethers.provider);
      await admin.sendTransaction({ to: ownerA.address, value: ethers.parseEther("1") });
      const r = registry.connect(ownerSigner);
      for (const call of [
        () => r.updateEndpoint("https://evil"),
        () => r.updateDisplayName("Evil"),
        () => r.rotateKey(h("evil"), false),
        () => r.deregister(),
      ]) {
        await expect(call()).to.be.revertedWithCustomError(registry, "NodeNotActive");
      }
    });
  });

  describe("setOfficer", function () {
    beforeEach(async function () {
      await registerAs(registry, nodeA, keyA, "https://a", "A");
    });

    it("adds and removes an officer with the owner's signature", async function () {
      await expect(addOfficer(registry, nodeA, officer1.address))
        .to.emit(registry, "OfficerSet").withArgs(nodeA.address, officer1.address, true, 1n);
      expect(await registry.isOfficer(nodeA.address, officer1.address)).to.be.true;
      expect(await registry.isOfficer(nodeB.address, officer1.address)).to.be.false;
      await expect(addOfficer(registry, nodeA, officer1.address, false))
        .to.emit(registry, "OfficerSet").withArgs(nodeA.address, officer1.address, false, 2n);
      expect(await registry.isOfficer(nodeA.address, officer1.address)).to.be.false;
      expect(await registry.ownerNonce(nodeA.address)).to.equal(3n);
    });

    it("the operator alone cannot add an officer", async function () {
      const sig = await signSetOfficer(registry, ownerFor(nodeB), nodeA, officer1.address, true);
      await expect(registry.connect(nodeA).setOfficer(officer1.address, true, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      // the operator signs for itself
      const selfSig = await signSetOfficer(registry, nodeA, nodeA, officer1.address, true);
      await expect(registry.connect(nodeA).setOfficer(officer1.address, true, FAR, selfSig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
    });

    it("a signature is bound to officer, flag and nonce (no replay)", async function () {
      const sig = await signSetOfficer(registry, ownerA, nodeA, officer1.address, true);
      await expect(registry.connect(nodeA).setOfficer(stranger.address, true, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      await expect(registry.connect(nodeA).setOfficer(officer1.address, false, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      await registry.connect(nodeA).setOfficer(officer1.address, true, FAR, sig);
      await expect(registry.connect(nodeA).setOfficer(officer1.address, true, FAR, sig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
    });

    it("rejects a zero officer, the operator itself and expired signatures", async function () {
      for (const bad of [ethers.ZeroAddress, nodeA.address]) {
        const sig = await signSetOfficer(registry, ownerA, nodeA, bad, true);
        await expect(registry.connect(nodeA).setOfficer(bad, true, FAR, sig))
          .to.be.revertedWithCustomError(registry, "InvalidOfficer");
      }
      const past = BigInt(await time.latest()) - 1n;
      const sig = await signSetOfficer(registry, ownerA, nodeA, officer1.address, true, past);
      await expect(registry.connect(nodeA).setOfficer(officer1.address, true, past, sig))
        .to.be.revertedWithCustomError(registry, "SignatureExpired");
    });

    it("only an active node can call it", async function () {
      const sig = await signSetOfficer(registry, ownerFor(nodeB), nodeB, officer1.address, true);
      await expect(registry.connect(nodeB).setOfficer(officer1.address, true, FAR, sig))
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
    });
  });

  describe("freezeNode", function () {
    beforeEach(async function () {
      await registerAs(registry, nodeA, keyA, "https://a", "A");
    });

    it("anyone relays the owner's signature; the node goes inactive for good", async function () {
      const sig = await signFreeze(registry, ownerA, nodeA.address);
      await expect(registry.connect(stranger).freezeNode(nodeA.address, FAR, sig))
        .to.emit(registry, "NodeFrozen").withArgs(nodeA.address, ownerA.address);
      expect(await registry.isActive(nodeA.address)).to.be.false;
      expect(await registry.frozen(nodeA.address)).to.be.true;
      await expect(registerAs(registry, nodeA, h("k2"), "https://a", "A"))
        .to.be.revertedWithCustomError(registry, "NodeIsFrozen");
      const again = await signFreeze(registry, ownerA, nodeA.address);
      await expect(registry.freezeNode(nodeA.address, FAR, again))
        .to.be.revertedWithCustomError(registry, "NodeIsFrozen");
      const off = await signSetOfficer(registry, ownerA, nodeA, officer1.address, true);
      await expect(registry.connect(nodeA).setOfficer(officer1.address, true, FAR, off))
        .to.be.revertedWithCustomError(registry, "NodeNotActive");
    });

    it("works while paused and after the operator deregistered", async function () {
      await registry.connect(admin).pause();
      await registry.connect(nodeA).deregister();
      const sig = await signFreeze(registry, ownerA, nodeA.address);
      await expect(registry.freezeNode(nodeA.address, FAR, sig)).to.emit(registry, "NodeFrozen");
    });

    it("rejects the operator's own signature, stale nonces, unknown nodes and expiry", async function () {
      const opSig = await signFreeze(registry, nodeA, nodeA.address);
      await expect(registry.freezeNode(nodeA.address, FAR, opSig))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      const stale = await signFreeze(registry, ownerA, nodeA.address, FAR, 0n); // nonce is 1 now
      await expect(registry.freezeNode(nodeA.address, FAR, stale))
        .to.be.revertedWithCustomError(registry, "InvalidSignature");
      const unknown = await signFreeze(registry, ownerFor(nodeB), nodeB.address);
      await expect(registry.freezeNode(nodeB.address, FAR, unknown))
        .to.be.revertedWithCustomError(registry, "UnknownNode");
      const past = BigInt(await time.latest()) - 1n;
      const expired = await signFreeze(registry, ownerA, nodeA.address, past);
      await expect(registry.freezeNode(nodeA.address, past, expired))
        .to.be.revertedWithCustomError(registry, "SignatureExpired");
    });

    it("EmbassyJobs sees a frozen node as inactive", async function () {
      const Jobs = await ethers.getContractFactory("EmbassyJobs");
      const jobs = await Jobs.deploy(await registry.getAddress(), admin.address);
      await registerAs(registry, nodeB, h("kB"), "https://b", "B");
      const sig = await signFreeze(registry, ownerA, nodeA.address);
      await registry.freezeNode(nodeA.address, FAR, sig);
      await expect(jobs.connect(nodeB).proposeLink(nodeA.address, h("scope")))
        .to.be.revertedWithCustomError(jobs, "NodeInactive").withArgs(nodeA.address);
    });
  });
});
