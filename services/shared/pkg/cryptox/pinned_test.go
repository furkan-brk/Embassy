package cryptox

// pinnedKEK is Argon2id("correct horse battery staple", "0123456789abcdef",
// t=3, m=65536 KiB, p=2, 32 bytes), cross-checked on 24 Nov 2026 against an
// independent implementation (Python argon2-cffi hash_secret_raw, Type.ID).
const pinnedKEK = "52a72337c144851f42dda54f01e3dbc218e56b0aba9aa28618e1426c81bb8bc5"
