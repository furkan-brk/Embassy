"""Embassy RAD — elle yerleştirilmiş durum diyagramları (matplotlib).

PlantUML'in otomatik düzeni Fig 11 ve Fig 12a'da geçiş etiketlerini üst üste bindiriyor;
bu iki şekil deterministik koordinatlarla çizilir.

Kullanım:  python stated.py <çıktı_dizini>
"""
import os
import sys
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch, FancyArrowPatch, Circle

FONT = "Arial"
INK = "#44546A"
FILL = "#D9E2F3"
BW, BH = 1.30, 0.42


def anchor(c1, c2, w, h):
    """c1 merkezinden c2'ye giden doğrunun c1 dikdörtgeninin kenarıyla kesişimi."""
    (x1, y1), (x2, y2) = c1, c2
    dx, dy = x2 - x1, y2 - y1
    if dx == 0 and dy == 0:
        return c1
    sx = (w / 2) / abs(dx) if dx else 1e9
    sy = (h / 2) / abs(dy) if dy else 1e9
    s = min(sx, sy)
    return (x1 + dx * s, y1 + dy * s)


def render(name, size, nodes, edges, outdir, notes=(), legend=None):
    """nodes: id -> (x, y, label, final). edges: (src, dst, label, (lx, ly), rad).
    src '*' = başlangıç noktası (nodes['*'] = (x,y)). Koordinatlar inç, y aşağı artar."""
    W, H = size
    fig = plt.figure(figsize=(W, H), dpi=300)
    ax = fig.add_axes([0, 0, 1, 1])
    ax.set_xlim(0, W)
    ax.set_ylim(H, 0)
    ax.axis("off")
    for nid, v in nodes.items():
        if nid == "*":
            ax.add_patch(Circle((v[0], v[1]), 0.09, fc=INK, ec=INK, zorder=5))
            continue
        x, y, label, final = v
        for pad, lw in ((0.0, 1.0),) + (((0.045, 0.8),) if final else ()):
            ax.add_patch(FancyBboxPatch((x - BW / 2 - pad, y - BH / 2 - pad), BW + 2 * pad, BH + 2 * pad,
                                        boxstyle="round,pad=0,rounding_size=0.09",
                                        fc=FILL if pad == 0 else "none", ec=INK, lw=lw, zorder=4))
        ax.text(x, y, label, ha="center", va="center", fontsize=8.2, family=FONT,
                color="#111111", zorder=6, linespacing=1.1)
    for src, dst, label, (lx, ly), rad in edges:
        if src == dst:
            x, y = nodes[src][0], nodes[src][1]
            p1, p2 = (x - 0.3, y - BH / 2), (x + 0.3, y - BH / 2)
            ax.add_patch(FancyArrowPatch(p1, p2, connectionstyle="arc3,rad=-1.6",
                                         arrowstyle="-|>,head_length=4,head_width=2.4", mutation_scale=1.4,
                                         color=INK, lw=0.9, zorder=3))
            ax.text(x + lx, y + ly, label, ha="center", va="center", fontsize=7.2, family=FONT,
                    color="#222222", zorder=7)
            continue
        c1 = (nodes[src][0], nodes[src][1])
        c2 = (nodes[dst][0], nodes[dst][1])
        if src == "*":
            p1 = (c1[0] + 0.09, c1[1]) if c2[0] > c1[0] else (c1[0], c1[1] + 0.09)
        else:
            p1 = anchor(c1, c2, BW, BH)
        p2 = anchor(c2, c1, BW, BH)
        ax.add_patch(FancyArrowPatch(p1, p2, connectionstyle=f"arc3,rad={rad}",
                                     arrowstyle="-|>,head_length=4,head_width=2.4", mutation_scale=1.4,
                                     color=INK, lw=0.9, zorder=3, shrinkA=0, shrinkB=0))
        mx, my = (p1[0] + p2[0]) / 2 + lx, (p1[1] + p2[1]) / 2 + ly
        if label:
            ax.text(mx, my, label, ha="center", va="center", fontsize=7.2, family=FONT,
                    color="#222222", zorder=7, linespacing=1.1,
                    bbox=dict(fc="white", ec="none", pad=0.8, alpha=0.95))
    for (x, y, text) in notes:
        ax.text(x, y, text, ha="left", va="top", fontsize=7.4, family=FONT, color="#222222",
                linespacing=1.25, bbox=dict(fc="#FFF2CC", ec="#BF9000", lw=0.8, boxstyle="round,pad=0.35"),
                zorder=7)
    if legend:
        ax.text(0.1, H - 0.1, legend, ha="left", va="bottom", fontsize=7, family=FONT,
                color="#555555", style="italic")
    os.makedirs(outdir, exist_ok=True)
    fig.savefig(os.path.join(outdir, name + ".png"), dpi=300, facecolor="white")
    plt.close(fig)


def build(outdir):
    # Fig 11 — ReportAgreement
    nodes = {
        "*": (0.35, 2.55),
        "P": (1.45, 2.55, "Proposed", False),
        "A": (3.55, 1.05, "Active", False),
        "F": (5.65, 0.45, "Fulfilled", True),
        "E": (5.65, 1.35, "Expired", True),
        "C": (5.65, 2.25, "Cancelled", True),
        "R": (5.65, 3.15, "Rejected", True),
    }
    edges = [
        ("*", "P", "propose()", (0.02, -0.22), 0.0),
        ("P", "A", "accept()\nby provider", (-0.42, -0.10), 0.0),
        ("P", "E", "validUntil passed", (-0.05, -0.17), 0.0),
        ("P", "C", "withdrawn by\nrequester", (-0.35, 0.17), 0.0),
        ("P", "R", "reject() by provider", (-0.1, 0.20), 0.0),
        ("A", "F", "maxRuns reached and\nlast report verified", (-0.25, -0.30), 0.0),
        ("A", "E", "validUntil\npassed", (-0.12, -0.22), 0.0),
        ("A", "C", "cancelled by\nmutual consent", (0.30, 0.30), 0.0),
    ]
    render("fig11", (6.5, 3.75), nodes, edges, outdir,
           legend="Double border = final state")

    # Fig 12a — Link (A = requester, B = provider)
    nodes = {
        "*": (0.16, 1.25),
        "N": (1.0, 1.25, "No link", False),
        "P": (3.2, 1.25, "Proposed", False),
        "K": (3.2, 3.25, "Countered", False),
        "A": (5.6, 1.25, "Active", False),
        "V": (5.6, 3.25, "Revoked", False),
    }
    edges = [
        ("*", "N", "", (0, 0), 0.0),
        ("N", "P", "A: proposeLink\n(scopeHash)", (0, -0.40), -0.25),
        ("P", "N", "B: rejectLink", (0, 0.33), -0.25),
        ("P", "A", "B: acceptLink\n(expectedScopeHash)", (0, 0.30), 0.0),
        ("P", "K", "B: counterLink\n(scopeHash)", (0.62, 0.0), 0.0),
        ("K", "A", "A: acceptCounter\n(expectedScopeHash)", (0.45, 0.22), 0.0),
        ("K", "N", "A: rejectLink", (-0.30, 0.25), 0.0),
        ("A", "V", "A or B:\nrevokeLink", (0.50, 0.0), 0.0),
        ("A", "A", "B: setGrant\n(version +1)", (0.02, -0.88), 0.0),
    ]
    render("fig12a", (6.5, 4.85), nodes, edges, outdir,
           notes=[(0.3, 3.95, "Effective scope = agreed scope + grant. proposeLink while Active renegotiates; the agreed\n"
                              "scope stays in force until the new one is accepted. revokeLink is also possible while a\n"
                              "proposal is pending. A revoked link can be proposed again (proposeLink).\n"
                              "Open jobs can still be closed after a revoke.")])


if __name__ == "__main__":
    build(sys.argv[1] if len(sys.argv) > 1 else "out")
