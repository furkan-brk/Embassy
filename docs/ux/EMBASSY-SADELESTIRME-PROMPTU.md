# Embassy sadeleştirme promptu (EN) — Toolsets, Approvals, Audit

> **Not (2026-10-12):** Bu prompt yerine [`REVIZYON-PROMPTU-v4.md`](REVIZYON-PROMPTU-v4.md) geçer.

> **Not (2026-10-11):** Bu prompt yerine [`REVIZYON-PROMPTU-v3.md`](REVIZYON-PROMPTU-v3.md) geçer (dört alan tek parça).

> **Neden:** `REVIZYON-PROMPTU.md` v2 ile üretilen ekranlar eski yoğun düzene döndü. Ekran görüntülerinde:
> Toolsets'te üç sıra filtre çipi (Source / Status / Tool / Result), her satırda 3–4 rozet, listede ilerleme çubuğu,
> sparkline ve 7 sütunlu çağrı tablosu; Approvals'ta üç grup + Delivery listesi tek dar sütunda, her yerde kırmızı
> "Allow"; Audit'te 9 sütun, iki hash sütunu, filtre çipleri ve uzun açıklama.
> **Kök neden:** önceki prompt her sekme için 8–10 öğe sayıyordu ve yoğunluk sınırı vermiyordu. Bu prompt tersini yapar:
> sert yoğunluk bütçeleri koyar, ayrıntıyı açılır satırlara iter.
>
> Bu prompt Toolsets, Approvals ve Audit için `REVIZYON-PROMPTU.md`'deki ilgili maddelerin **yerine geçer**. Embassies ve
> Contracts sekmeleri aynı kurallara tabidir. Mimari gerekçeler: [`EMBASSY.md`](EMBASSY.md).

## Bu promptun yaptığı üç şey

1. Her ekran için sayılabilir bütçe: tek kırmızı düğme, satır başına en fazla bir rozet, en fazla 4 sütun, en fazla 3 açık bölüm.
2. "Sağlıklıysa sessiz": durum yalnız istisnada gösterilir; grup için geçerli bilgi grup başlığına gider.
3. Ayrıntı kaldırılmaz, taşınır: hash'ler satır açılınca, tam çağrı günlüğü Audit'te, teslim durumları Contracts'ta.

---

```text
Rebuild three Embassy tabs — Toolsets, Approvals and Audit — to be much simpler. The previous version of these tabs
is too dense and looks nothing like the rest of the app. Do NOT carry over its layout; rebuild from the rules below.
The Embassies and Contracts tabs follow the same rules; keep their content otherwise.

WHAT WENT WRONG (drop all of this)
- Chip rows used as filters (Source, Status, Tool, Result, Contract, Embassy), sometimes three rows of them.
- Several outlined badges on every row (status + "Local · stays in network" + "Leaves network" + "Read-only" +
  "Active").
- Quota progress bars in list rows, a calls-per-day sparkline, and a 7-column call log table inside a toolset.
- An embassy switcher inside Toolsets and a "Send envoy" button inside a toolset.
- Red buttons everywhere ("+ Add toolset", every "Allow").
- A 9-column audit table with two hash columns and the actor on every row, plus a long explanatory paragraph above it.
- Delivery states mixed into Approvals; three groups plus a delivery list squeezed into one narrow column.
- Phase labels ("PLANNED", "E9") drawn as badges in the sidebar.

BENCHMARK
Settings › API Keys and Lore are the density reference: one title, one line of description, one primary action, a plain
list with at most two lines per row, and details only after a row is picked.

HARD RULES FOR EVERY EMBASSY SCREEN
1. One red primary button per screen. Everything else is a text button or a neutral outlined button.
2. At most ONE badge per row, and only for an exception (Degraded, Paused, Broken, Waiting). A healthy item shows no
   status at all.
3. A fact that is true for a whole group goes in the group heading, never repeated on each row.
4. No chip rows. A screen may have one search field and at most one dropdown filter. The default view must not need
   filtering.
5. Tables have at most four columns. Monospace only for ids and hashes, and hashes stay hidden until a row is opened.
6. A detail pane shows at most three sections open. Everything else is a collapsed one-line "Details" row that expands.
7. No sparklines, no progress bars, no charts. Numbers are plain text ("1,240 of 5,000 today").
8. Never show the same fact in both the list and the detail.
9. Same page skeleton as the other tabs: kicker, title, one-line description, tab strip, content. Phase labels are not
   badges in the sidebar; where needed, show one muted line "Planned" inside the page.

TOOLSETS
- No embassy switcher: toolsets belong to your own embassy. No "Send envoy" here.
- Top of the tab: a search field on the left and the single red button "Add toolset" on the right.
- List with two kicker groups: "On your embassy" and "From Agent Tale · data leaves your network" (that phrase lives in
  the heading only). Row = name, then one muted line such as "OpenAPI · 8 tools". A status word appears only when the
  toolset is not healthy.
- Detail, open by default: a header (name; one muted line "Reported by runner · checked 2 min ago"; the URL in muted
  monospace), then Tools as a three-column list: tool with a one-line description, "Read-only" or "Writes" as plain text,
  and an on/off switch.
- Collapsed "Details" rows, one line each: Used in contracts · Quota and spend · Credentials · Who can use it · Recent
  calls. "Recent calls" shows the last five as single lines (time, tool, ok or error, "View") and a link "See all in
  Audit". The full call log lives in Audit, filtered by toolset; it is not drawn inside the toolset.
- "Add toolset" opens the existing dry-run wizard, unchanged.

APPROVALS
- Description line: "Things that need a person at this embassy." One list only, titled "Needs you", oldest first. Row =
  a plain sentence ("Allow get_ledger_close?" or "Release: Variance check — ledger close") and one muted line
  ("CT-0042 · waiting 2 h"). A reason such as "requested outside the schedule" is part of that muted line as plain text.
  No badges and no buttons in the list.
- Picking a row opens the detail on the right.
  - Permission request: what is asked, by whom, size, the reason, then two actions: "Allow" (neutral solid) and
    "Decline…". Nothing else.
  - Report: the report text and its table first. Then one muted line "Checks passed · schema, egress policy" that
    expands into the details, and one line "Relied on 4 tool calls" that expands into the list. Then a small three-line
    block: fulfils, approver, content hash. Actions pinned at the bottom: "Approve and sign" (the screen's one red
    button) and "Reject", with "Reject and re-run" inside the Reject menu.
- Delivery states do not appear here. They move to the Contracts tab as the status of each run on a contract's page.
- A role that cannot act sees disabled buttons with a tooltip, not a banner. Empty state: "Nothing is waiting for you."

AUDIT
- Header area: one line "Append-only record. Each row is hashed with the one before it." On the right, "Verify
  chain" (outlined) and a "…" menu that holds "Cross-check with Monad" and "Export JSON".
- One status line under it: "Chain intact · verified 2 min ago", or "Broken at row 14" in the warning colour.
- One search field and one dropdown "All contracts". No chip rows.
- The list is grouped by day with day headings, so times read HH:MM:SS. A row has three parts: time, a plain sentence
  ("Report drafted · RP-1002", "Run allowed by auto-allow · run-1002"), and a muted "CT-0042 · Delta Finance". A small
  "on-chain" arrow sits at the far right only on rows that have a transaction.
- Opening a row reveals the rest: actor, payload hash, previous hash, transaction. This is the only place hashes show.
- Show 25 rows, then "Load more".
- Tampered state: the first broken row gets a thin red line, the status line says where, and later rows are dimmed.

DELIVER
- Light and dark versions of: Toolsets (a healthy toolset selected, a degraded one selected, empty), Approvals (a
  permission request selected, a report selected, empty), Audit (normal, one row opened, tampered).
- A change log with one line per hard rule: what you removed, merged or moved, and anything that did not fit.
```
