// Cross-language canonical form check (F-FND-05): the JS side must produce
// the same JCS bytes and SHA-256 hashes as services/shared/pkg/canon (Go) for
// the shared vector file.
const { expect } = require("chai");
const crypto = require("crypto");
const fs = require("fs");
const path = require("path");
const { canonicalize } = require("./helpers/jcs");

const vectors = JSON.parse(
  fs.readFileSync(path.join(__dirname, "../../services/shared/pkg/canon/testdata/vectors.json"), "utf8"),
);
const sha256 = (s) => crypto.createHash("sha256").update(Buffer.from(s, "utf8")).digest();

describe("Canonical form vectors (RFC 8785 + plan §7)", function () {
  for (const tc of vectors.jcs) {
    it(`jcs: ${tc.name}`, function () {
      expect(canonicalize(JSON.parse(tc.input))).to.equal(tc.canonical);
    });
  }

  it("numbers use the ECMAScript format", function () {
    for (const tc of vectors.numbers) {
      expect(canonicalize(JSON.parse(tc.input)), tc.input).to.equal(tc.output);
    }
  });

  for (const tc of vectors.hashes) {
    it(`sha256: ${tc.name}`, function () {
      expect(tc.sha256).to.match(/^[0-9a-f]{64}$/);
      expect(sha256(canonicalize(tc.value)).toString("hex")).to.equal(tc.sha256);
    });
  }

  it("audit entry hash chain", function () {
    let prev = Buffer.alloc(32); // genesis
    for (const e of vectors.audit_chain) {
      const payloadHash = sha256(canonicalize(e.payload_refs));
      const metaHash = sha256(canonicalize(e.meta));
      const h = crypto.createHash("sha256").update(Buffer.concat([prev, payloadHash, metaHash])).digest();
      expect(h.toString("hex"), `entry ${e.meta.idx}`).to.equal(e.entry_hash);
      prev = h;
    }
  });
});
