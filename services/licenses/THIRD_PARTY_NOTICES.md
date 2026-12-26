# Third-party notices

Embassy is distributed under its own licence (see `LICENSE` and `NOTICE.md`),
which does not cover the third-party libraries below. This file satisfies ADR-K03 rule L3
(`docs/mimari/embassy/adr/ADR-K03-go-ethereum-lisansi.md`); every Embassy Docker
image carries it, the licence texts and a link to the exact source under
`/licenses/` (rule L4).

## go-ethereum — named exception (LGPL-3.0-only)

| | |
|---|---|
| Module | `github.com/ethereum/go-ethereum` |
| Version | v1.13.14 |
| Licence of the library packages used | GNU Lesser General Public License v3.0 — full text: `LICENSES/LGPL-3.0.txt` |
| Licence of its `cmd/` programs (never imported) | GNU General Public License v3.0 — full text: `LICENSES/GPL-3.0.txt` |
| Source | https://github.com/ethereum/go-ethereum/tree/v1.13.14 |

Embassy uses go-ethereum **unmodified** as a library (secp256k1, keccak,
transactions, ABI encoding, RPC client): no fork, no vendored patch, no
`replace` directive (L1), and no package under `cmd/` is imported (L2). The
CI licence gate (`.github/scripts/check-go-licenses.sh`) enforces both rules
and the presence of this file.

Go links statically. To meet LGPL-3.0 §4(d) — the ability to relink against a
modified go-ethereum — `NOTICE.md` permits that relinking, and the complete
corresponding Embassy source is at https://github.com/furkan-brk/Embassy ; each
image records the exact commit in `/licenses/SOURCE`. Anyone who received an
image but cannot open the repository can ask its owner for that source.

## reown_core / reown_sign — named exception (WalletConnect Community License Agreement)

| | |
|---|---|
| Packages | `reown_core`, `reown_sign` (Flutter, `apps/packages/agent_tale_embassy_ui`) |
| Licence | WalletConnect Community License Agreement (Release Date: 20 August 2025) — full text: `LICENSES/WALLETCONNECT-COMMUNITY.txt` |
| Copyright notice | Portions © 2025 Reown, Inc. All Rights Reserved |

Used unmodified by the Embassy Mobile Approver (`EPIC 9, F-MOB-03`) for mobile
WalletConnect v2 EIP-712 signing. Free commercial threshold is 500 MAU /
2,500,000 monthly RPCs (Section 3); tracked as an explicit ADR-K03 exception in
`.github/scripts/check-flutter-licenses.py`.

## Other Go dependencies

All other Go dependencies carry a licence from the permissive allow-list
(MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC), checked on every build
with `go-licenses` (NFR-I6). Generate the full per-module list with:

```bash
go install github.com/google/go-licenses@v1.6.0
cd services/mcpbase-service && go-licenses report ./...
```
