"""Embassy RAD — Fig 15a: gelen iş karar akışı (matplotlib).

PlantUML'in dikey activity düzeni bu akışı çok uzun/ince yapıyor; burada ana akış solda,
ret sonuçları sağda hizalı olarak çizilir.

Kullanım:  python flowd.py <çıktı_dizini>
"""
import os
import sys
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch, Polygon, Circle, FancyArrowPatch

FONT = "Arial"
INK = "#44546A"
FILL = "#D9E2F3"
DEC = "#FFF2CC"
DEC_EDGE = "#BF9000"
W = 6.5
CX = 2.45      # ana akış ekseni
RX = 5.45      # ret kutuları ekseni


def box(ax, x, y, w, h, text, fc=FILL, ec=INK):
    ax.add_patch(FancyBboxPatch((x - w / 2, y - h / 2), w, h, boxstyle="round,pad=0,rounding_size=0.08",
                                fc=fc, ec=ec, lw=1.0, zorder=4))
    ax.text(x, y, text, ha="center", va="center", fontsize=8, family=FONT, color="#111111",
            zorder=6, linespacing=1.12)


def diamond(ax, x, y, w, h, text):
    ax.add_patch(Polygon([(x, y - h / 2), (x + w / 2, y), (x, y + h / 2), (x - w / 2, y)],
                         closed=True, fc=DEC, ec=DEC_EDGE, lw=1.0, zorder=4))
    ax.text(x, y, text, ha="center", va="center", fontsize=7.6, family=FONT, color="#111111",
            zorder=6, linespacing=1.1)


def arrow(ax, p1, p2, label=None, lx=0.0, ly=0.0):
    ax.add_patch(FancyArrowPatch(p1, p2, arrowstyle="-|>,head_length=4,head_width=2.4",
                                 mutation_scale=1.4, color=INK, lw=0.9, zorder=3, shrinkA=0, shrinkB=0))
    if label:
        ax.text((p1[0] + p2[0]) / 2 + lx, (p1[1] + p2[1]) / 2 + ly, label, ha="center", va="center",
                fontsize=7.4, family=FONT, color="#222222", zorder=7,
                bbox=dict(fc="white", ec="none", pad=0.6))


def build(outdir):
    H = 7.75
    fig = plt.figure(figsize=(W, H), dpi=300)
    ax = fig.add_axes([0, 0, 1, 1])
    ax.set_xlim(0, W)
    ax.set_ylim(H, 0)
    ax.axis("off")

    # satır merkezleri
    y_start = 0.25
    y_a0 = 0.78
    y_d1 = 1.72
    y_a1 = 2.62
    y_d2 = 3.45
    y_d3 = 4.42
    y_d4 = 5.40
    y_a2 = 6.22
    y_a3 = 7.00

    ax.add_patch(Circle((CX, y_start), 0.1, fc=INK, ec=INK, zorder=5))
    arrow(ax, (CX, y_start + 0.1), (CX, y_a0 - 0.22))
    box(ax, CX, y_a0, 3.5, 0.44, "JobCreated event addressed to this node\n(read from a finalized block)")
    arrow(ax, (CX, y_a0 + 0.22), (CX, y_d1 - 0.46))

    dh, dw = 0.92, 3.7
    diamond(ax, CX, y_d1, dw, dh, "Cheap checks pass?\n(link version, size, rate limit,\nduplicate blob, key revoked)")
    arrow(ax, (CX, y_d1 + dh / 2), (CX, y_a1 - 0.22), "yes", lx=0.2)
    box(ax, CX, y_a1, 3.5, 0.44, "Fetch the blob from the sender\n(signed request, network guard)")
    arrow(ax, (CX, y_a1 + 0.22), (CX, y_d2 - 0.36))

    dh2 = 0.72
    diamond(ax, CX, y_d2, dw, dh2, "Hash matches and\ndecryption succeeds?")
    arrow(ax, (CX, y_d2 + dh2 / 2), (CX, y_d3 - dh2 / 2), "yes", lx=0.2)
    diamond(ax, CX, y_d3, dw, dh2, "Tool in the effective scope of\nthe job's link version?")
    arrow(ax, (CX, y_d3 + dh2 / 2), (CX, y_d4 - dh2 / 2), "yes", lx=0.2)
    diamond(ax, CX, y_d4, dw, dh2 + 0.1, "Policy: automatic, or approved\nby the Provider Officer?")
    arrow(ax, (CX, y_d4 + dh2 / 2 + 0.05), (CX, y_a2 - 0.25), "yes", lx=0.2)
    box(ax, CX, y_a2, 3.5, 0.5, "acceptJob and wait until\nthe acceptance is finalized")
    arrow(ax, (CX, y_a2 + 0.25), (CX, y_a3 - 0.3))
    box(ax, CX, y_a3, 3.7, 0.6,
        "Execute the tool through the MCP tool layer,\nencrypt the result for node A and store it,\ncompleteJob(resultHash, ok)")

    rejects = [(y_d1, "rejectJob\n(reason 2, 3, 4, 6 or 8)"), (y_d2, "rejectJob (reason 7)"),
               (y_d3, "rejectJob (reason 1)"), (y_d4, "rejectJob (reason 5)")]
    for yy, text in rejects:
        arrow(ax, (CX + dw / 2, yy), (RX - 0.75, yy), "no", lx=0.0, ly=-0.14)
        box(ax, RX, yy, 1.5, 0.5, text, fc="#F8E0E0", ec="#A33")
    ax.text(RX, y_d1 - 0.62, "Rejection (on-chain, B pays the gas)", ha="center", va="center", fontsize=7.4,
            family=FONT, style="italic", color="#555555")
    ax.text(CX, 7.58, "Reason codes: 1 scope, 2 quota, 3 size, 4 link, 5 officer, 6 key revoked, "
            "7 blob unavailable, 8 duplicate.", ha="center", va="center", fontsize=7, family=FONT,
            style="italic", color="#555555")
    os.makedirs(outdir, exist_ok=True)
    fig.savefig(os.path.join(outdir, "fig15a.png"), dpi=300, facecolor="white")
    plt.close(fig)


if __name__ == "__main__":
    build(sys.argv[1] if len(sys.argv) > 1 else "out")
