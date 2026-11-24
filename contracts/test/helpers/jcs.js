// RFC 8785 JSON Canonicalization Scheme for the cross-language vectors
// (F-FND-05). ECMAScript already defines the two hard parts: JSON.stringify
// escapes strings exactly as JCS requires and String(number) is the JCS
// number format. JCS only adds member sorting by UTF-16 code units, which is
// Array.prototype.sort's default for strings.
function canonicalize(value) {
  if (value === null || typeof value !== "object") {
    if (typeof value === "number" && !Number.isFinite(value)) {
      throw new Error("JCS: NaN/Infinity are not JSON numbers");
    }
    return JSON.stringify(value);
  }
  if (Array.isArray(value)) {
    return "[" + value.map(canonicalize).join(",") + "]";
  }
  const keys = Object.keys(value).sort();
  return "{" + keys.map((k) => JSON.stringify(k) + ":" + canonicalize(value[k])).join(",") + "}";
}

module.exports = { canonicalize };
