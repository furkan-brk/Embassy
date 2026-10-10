"""Embassy RAD — use case diyagramları (matplotlib).

PlantUML use case düzeni çizgileri kesiyor ve okunmaz oluyor; bu yüzden use case
şekilleri burada deterministik bir ızgarayla çizilir: solda insan aktörler, ortada
sistem sınırı, sağda dış sistemler. Çoklu bağlantılar dikey "bus" çizgisiyle toplanır.

Kullanım:  python ucd.py <çıktı_dizini>
"""
import sys
import os
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.patches import Ellipse, Circle, Rectangle, FancyArrowPatch

FONT = "Arial"
INK = "#44546A"
FILL = "#D9E2F3"
BOUND_FILL = "#F6F8FC"
BOUND_EDGE = "#8497B0"
W = 6.5            # şekil genişliği (inç) = docx'teki ~16.5 cm
EW, EH = 2.7, 0.52  # use case elips boyutu
PITCH_MIN_GAP = 0.20
PITCH_REL_GAP = 0.50
TOP = 0.62
ACTOR_H = 0.62


def actor(ax, x, y, label):
    # y ekseni aşağı doğru artar: baş yukarıda (y-0.20), etiket altta
    r = 0.075
    ax.add_patch(Circle((x, y - 0.20), r, fc="white", ec=INK, lw=1.0, zorder=5))
    ax.plot([x, x], [y - 0.125, y + 0.04], color=INK, lw=1.0, zorder=5)
    ax.plot([x - 0.12, x + 0.12], [y - 0.08, y - 0.08], color=INK, lw=1.0, zorder=5)
    ax.plot([x, x - 0.10], [y + 0.04, y + 0.20], color=INK, lw=1.0, zorder=5)
    ax.plot([x, x + 0.10], [y + 0.04, y + 0.20], color=INK, lw=1.0, zorder=5)
    ax.text(x, y + 0.27, label, ha="center", va="top", fontsize=7.6,
            family=FONT, color="#111111", linespacing=1.15)


def draw(name, title, rows, left, right, rels, outdir, boundary_title=None):
    """rows: [(uc_id, 'metin')] yukarıdan aşağı. left/right: [(label, [uc_id,...])].
    rels: [(src_id, dst_id, 'include'|'extend')] — ok src'den dst'ye."""
    ids = [r[0] for r in rows]
    related = {(a, b) for a, b, _ in rels} | {(b, a) for a, b, _ in rels}
    ys = {}
    y = TOP
    for i, (uid, _) in enumerate(rows):
        if i > 0:
            gap = PITCH_REL_GAP if (ids[i - 1], uid) in related else PITCH_MIN_GAP
            y += gap
        ys[uid] = y + EH / 2
        y += EH
    body_bottom = y + 0.25
    # aktör konumları
    def place(actors, x):
        pos = []
        for label, targets in actors:
            ay = sum(ys[t] for t in targets) / len(targets)
            pos.append([label, targets, ay])
        pos.sort(key=lambda p: p[2])
        for i in range(1, len(pos)):
            if pos[i][2] - pos[i - 1][2] < ACTOR_H + 0.28:
                pos[i][2] = pos[i - 1][2] + ACTOR_H + 0.28
        return pos
    lx, rx = 0.62, W - 0.62
    lpos, rpos = place(left, lx), place(right, rx)
    height = max(body_bottom + 0.15, max([p[2] for p in lpos + rpos] + [0]) + 0.75)
    fig = plt.figure(figsize=(W, height), dpi=300)
    ax = fig.add_axes([0, 0, 1, 1])
    ax.set_xlim(0, W)
    ax.set_ylim(height, 0)
    ax.axis("off")
    cx = W / 2
    bl, br = cx - EW / 2 - 0.16, cx + EW / 2 + 0.16
    ax.add_patch(Rectangle((bl, 0.12), br - bl, body_bottom - 0.12, fc=BOUND_FILL,
                           ec=BOUND_EDGE, lw=1.1, zorder=1))
    ax.text(cx, 0.26, boundary_title or title, ha="center", va="center", fontsize=9,
            weight="bold", family=FONT, color="#222222", zorder=2)

    def attach(uid, side):
        return (cx - EW / 2 if side == "L" else cx + EW / 2), ys[uid]

    def connect(plist, side):
        for label, targets, ay in plist:
            sx = lx + 0.14 if side == "L" else rx - 0.14
            for t in targets:
                x2, y2 = attach(t, side)
                ax.plot([sx, x2], [ay, y2], color=INK, lw=0.9, zorder=3)
    connect(lpos, "L")
    connect(rpos, "R")

    for uid, text in rows:
        ax.add_patch(Ellipse((cx, ys[uid]), EW, EH, fc=FILL, ec=INK, lw=1.0, zorder=4))
        ax.text(cx, ys[uid], f"{uid}  {text}", ha="center", va="center", fontsize=7.6,
                family=FONT, color="#111111", zorder=6, linespacing=1.1)

    for src, dst, kind in rels:
        ya, yb = ys[src], ys[dst]
        down = yb > ya
        p1 = (cx, ya + (EH / 2 if down else -EH / 2))
        p2 = (cx, yb - (EH / 2 if down else -EH / 2))
        ax.add_patch(FancyArrowPatch(p1, p2, arrowstyle="->,head_length=4,head_width=2.6",
                                     mutation_scale=1.4, color=INK, lw=0.9, ls=(0, (4, 3)), zorder=5))
        ax.text(cx + 0.08, (p1[1] + p2[1]) / 2, f"«{kind}»", ha="left", va="center",
                fontsize=7.2, style="italic", family=FONT, color="#222222", zorder=6,
                bbox=dict(fc=BOUND_FILL, ec="none", pad=0.6))

    for label, _, ay in lpos:
        actor(ax, lx, ay, label)
    for label, _, ay in rpos:
        actor(ax, rx, ay, label)
    os.makedirs(outdir, exist_ok=True)
    fig.savefig(os.path.join(outdir, name + ".png"), dpi=300, facecolor="white")
    plt.close(fig)


def build(outdir):
    # Fig 2 — düğüm yönetimi
    draw("fig02", "Embassy node administration",
         rows=[("UC-02", "Authenticate with\nwallet signature"),
               ("UC-01", "Register and\nconfigure node"),
               ("UC-03", "Register internal service\nas MCP tools"),
               ("UC-04", "Test MCP tool"),
               ("UC-05", "Connect to a peer\nEmbassy (pairing)"),
               ("UC-20", "Monitor node health")],
         left=[("Requester\nOfficer", ["UC-02"]),
               ("Provider\nOfficer", ["UC-02"]),
               ("Embassy\nAdministrator", ["UC-02", "UC-01", "UC-03", "UC-04", "UC-05", "UC-20"])],
         right=[("Monad\n(blockchain)", ["UC-01", "UC-05", "UC-20"]),
                ("Local LLM\nruntime", ["UC-20"])],
         rels=[("UC-04", "UC-03", "extend")], outdir=outdir)
    # Fig 3 — sözleşme oluşturma
    draw("fig03", "Step 1 – Contract creation",
         rows=[("UC-06", "Define report template\nand format"),
               ("UC-07", "Propose report\nagreement"),
               ("UC-08", "Review and accept or\nreject agreement"),
               ("UC-09", "Cancel or expire\nagreement"),
               ("UC-10", "Bind agent to\nagreement")],
         left=[("Requester\nOfficer", ["UC-06", "UC-07", "UC-09"]),
               ("Provider\nOfficer", ["UC-08", "UC-09"]),
               ("Embassy\nAdministrator", ["UC-10"])],
         right=[("Peer Embassy", ["UC-07", "UC-08"]),
                ("Monad\n(blockchain)", ["UC-07", "UC-08", "UC-09"])],
         rels=[("UC-07", "UC-06", "include")], outdir=outdir)
    # Fig 4 — yürütme ve denetim
    draw("fig04", "Step 2 – Contract execution and audit",
         rows=[("UC-11", "Execute agent locally"),
               ("UC-12", "Validate report against\nformat and egress policy"),
               ("UC-14", "Reject report or\nrequest re-run"),
               ("UC-13", "Review and approve\nreport"),
               ("UC-19", "Approve report\non mobile"),
               ("UC-15", "Deliver report to\nrequester"),
               ("UC-16", "Receive and verify\nreport"),
               ("UC-17", "Inspect audit trail"),
               ("UC-18", "Verify audit integrity")],
         left=[("Scheduler /\nAdministrator", ["UC-11"]),
               ("Embassy runner\n(system)", ["UC-12"]),
               ("Provider\nOfficer", ["UC-14", "UC-13", "UC-19"]),
               ("Embassy node\n(system)", ["UC-15"]),
               ("Requester\nOfficer", ["UC-16"]),
               ("Auditor", ["UC-17", "UC-18"])],
         right=[("Local or cloud\nLLM runtime", ["UC-11", "UC-12"]),
                ("Peer Embassy", ["UC-15", "UC-16"]),
                ("Monad\n(blockchain)", ["UC-15", "UC-16", "UC-18"])],
         rels=[("UC-11", "UC-12", "include"), ("UC-14", "UC-13", "extend"),
               ("UC-19", "UC-13", "extend")], outdir=outdir)
    # Fig 4a — federasyon: link ve anahtar yönetimi
    draw("fig04a", "Federation – links, keys and limits (node-to-node)",
         rows=[("UC-21", "Discover peer Embassies\non the node directory"),
               ("UC-22", "Propose, counter and\naccept a tool link"),
               ("UC-23", "Grant additional tools\nand revoke a link"),
               ("UC-27", "Rotate the node\nencryption key"),
               ("UC-30", "Set local limits for\nincoming jobs")],
         left=[("Requester\nOfficer", ["UC-21"]),
               ("Embassy\nAdministrator", ["UC-21", "UC-22", "UC-23", "UC-27", "UC-30"]),
               ("Provider\nOfficer", ["UC-30"])],
         right=[("Peer Embassy", ["UC-22"]),
                ("Monad\n(blockchain)", ["UC-21", "UC-22", "UC-23", "UC-27"])],
         rels=[], outdir=outdir)
    # Fig 4b — federasyon: iş değişimi
    draw("fig04b", "Federation – job exchange (node-to-node)",
         rows=[("UC-26", "Cancel an open job or\nlet it time out"),
               ("UC-24", "Call a remote Embassy\ntool from an agent"),
               ("UC-25", "Check and accept or\nreject an incoming job"),
               ("UC-29", "Recover missed\nblockchain events"),
               ("UC-28", "Delete expired blobs\nand inbound data")],
         left=[("Requester\nOfficer", ["UC-26"]),
               ("Agent / workflow\n(requester node)", ["UC-24"]),
               ("Provider\nOfficer", ["UC-25"]),
               ("Embassy node\n(system)", ["UC-25", "UC-29", "UC-28"]),
               ("Auditor", ["UC-28"])],
         right=[("Peer Embassy", ["UC-24", "UC-25"]),
                ("Monad\n(blockchain)", ["UC-24", "UC-26", "UC-25", "UC-29"]),
                ("Company internal\nservices", ["UC-25"])],
         rels=[("UC-26", "UC-24", "extend")], outdir=outdir)
    # Fig 4c — operatör yetenekleri
    draw("fig04c", "Operator capabilities of the Embassy",
         rows=[("UC-31", "Manage several Embassies\nfrom the terminal client"),
               ("UC-32", "Enrich a local run\nwith Lore context")],
         left=[("Embassy\nAdministrator", ["UC-31", "UC-32"])],
         right=[("Embassy nodes\n(several)", ["UC-31"]),
                ("Lore knowledge\nbase", ["UC-32"])],
         rels=[], outdir=outdir)


if __name__ == "__main__":
    build(sys.argv[1] if len(sys.argv) > 1 else "out")
