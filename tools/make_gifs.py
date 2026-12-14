#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) com PIL.

Os números vêm da própria demo (`bin/ara412 demo --json`), para o GIF
nunca divergir do programa. A cena é a folha de partitura do Ritmo
sobre madeira escura: dois sistemas de pauta, um compasso por semana,
notas entrando em sequência e o metrônomo piramidal oscilando no
andamento da semana de pico.
"""
import json
import math
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "assets"
W, H = 820, 460
WOOD_DARK = (36, 21, 9)
WOOD_LINE = (26, 14, 5)
PAPER = (246, 238, 216)
PAPER_LINE = (216, 201, 163)
INK = (43, 33, 24)
SOFT = (93, 74, 44)
STAFF = (74, 58, 34)
ACCENT = (122, 59, 30)
FADED = (160, 139, 95)
METRO_WOOD = (110, 68, 35)
METRO_LIGHT = (138, 90, 51)
CREAM = (243, 232, 207)
GOLD = (201, 162, 39)

SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"
SERIF_BI = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-BoldItalic.ttf"

# Clave de sol desenhada à mão: mesmos segmentos cúbicos do SVG/web.
# Caixa 64x150; a pauta ocupa y=34..106 e a espiral abraça o sol.
CLEF_SEGS = [
    ((30, 132), (18, 146), (4, 140), (8, 126)),
    ((8, 126), (11, 115), (24, 114), (29, 124)),
    ((29, 124), (33, 104), (35, 74), (37, 46)),
    ((37, 46), (38, 30), (39, 16), (34, 9)),
    ((34, 9), (29, 2), (19, 7), (21, 18)),
    ((21, 18), (23, 30), (34, 38), (40, 52)),
    ((40, 52), (48, 70), (52, 86), (44, 98)),
    ((44, 98), (35, 111), (16, 108), (13, 93)),
    ((13, 93), (10, 78), (24, 69), (36, 76)),
    ((36, 76), (46, 82), (45, 96), (35, 99)),
]


def font(path, size):
    try:
        return ImageFont.truetype(path, size)
    except OSError:
        return ImageFont.load_default()


def load_report():
    try:
        out = subprocess.run(
            [str(ROOT / "bin" / "ara412"), "demo", "--json"],
            capture_output=True, text=True, timeout=60, check=True,
        )
        return json.loads(out.stdout)
    except Exception as exc:  # pragma: no cover - caminho de emergência
        print(f"aviso: demo --json falhou ({exc}); usando valores embutidos", file=sys.stderr)
        weeks = [10, 9, 12, 10, 12, 9, 7, 12, 1, 14, 9, 8, 8, 8, 8, 11]
        merges = [1, 0, 1, 1, 0, 0, 1, 2, 0, 0, 1, 0, 0, 1, 0, 2]
        churn = [875, 774, 2164, 1661, 1058, 2104, 687, 1553,
                 14, 2900, 651, 1619, 832, 3753, 618, 927]
        return {
            "total_commits": 148, "merges": 10, "merge_pct": 6.76,
            "hygiene": {"score": 89.80, "grade": "B"},
            "cadence": {"commits_per_week": 9.42, "peak_hour": 11,
                        "peak_weekday": "quarta"},
            "weeks": [{"week": f"2026-W{2+i:02d}", "commits": c,
                       "churn": churn[i], "merges": merges[i]}
                      for i, c in enumerate(weeks)],
            "hot_files": [{"path": "web/app.js", "touches": 38}],
            "verdict": "Ritmo bom, com alguns compassos desafinados nas mensagens.",
        }


def cubic(p0, p1, p2, p3, n=36):
    pts = []
    for i in range(n + 1):
        t = i / n
        u = 1 - t
        pts.append((u**3 * p0[0] + 3 * u * u * t * p1[0] + 3 * u * t * t * p2[0] + t**3 * p3[0],
                    u**3 * p0[1] + 3 * u * u * t * p1[1] + 3 * u * t * t * p2[1] + t**3 * p3[1]))
    return pts


def draw_clef(d, x, top, gap):
    s = (4 * gap) / 72
    oy = top - 34 * s
    pts = []
    for seg in CLEF_SEGS:
        pts += cubic(*seg)[1 if pts else 0:]
    d.line([(x + px * s, oy + py * s) for px, py in pts],
           fill=INK, width=max(2, round(3.4 * s)), joint="curve")


def dynamics(commits, max_c):
    f = commits / max_c if max_c else 0
    return "pp" if f <= .12 else "p" if f <= .35 else "mf" if f <= .6 else "f" if f <= .85 else "ff"


def centered(d, cx, y, text, fnt, fill):
    d.text((cx - d.textlength(text, font=fnt) / 2, y), text, font=fnt, fill=fill)


def draw_sheet(report, shown):
    """A folha (784x432) com os sistemas; `shown` compassos já tocados."""
    sheet = Image.new("RGB", (784, 432), PAPER)
    d = ImageDraw.Draw(sheet)
    for base in range(96, 402, 96):  # pautas impressas ao fundo
        for i in range(5):
            y = base + i * 11
            d.line([16, y, 768, y], fill=PAPER_LINE, width=1)
    d.text((26, 18), "ARA 412", font=font(SERIF, 11), fill=SOFT)
    centered(d, 338, 18, "OP. 412 · PARA REPOSITÓRIO E GIT LOG", font(SERIF, 12), SOFT)
    centered(d, 338, 40, "R I T M O", font(SERIF_B, 54), INK)
    centered(d, 338, 102, "O histórico, no compasso.", font(SERIF_I, 16), ACCENT)

    weeks = report["weeks"]
    max_c = max(1, max(w["commits"] for w in weeks))
    max_churn = max(1, max(w["churn"] for w in weeks))
    peak = max(weeks, key=lambda w: w["commits"])
    bpm = max(50, min(140, peak["commits"] * 7))
    d.text((26, 122), "Allegro moderato (", font=font(SERIF_BI, 15), fill=INK)
    x = 26 + d.textlength("Allegro moderato (", font=font(SERIF_BI, 15))
    d.ellipse([x + 1, 131, x + 12, 139], fill=INK)
    d.line([x + 11, 135, x + 11, 116], fill=INK, width=2)
    d.polygon([(x + 11, 116), (x + 19, 120), (x + 18, 128), (x + 11, 124)], fill=INK)
    d.text((x + 22, 122), f"= {bpm})", font=font(SERIF_BI, 15), fill=INK)
    label = f"pico: {peak['commits']} commits ({peak['week']})"
    d.text((630 - d.textlength(label, font=font(SERIF_I, 12)), 124),
           label, font=font(SERIF_I, 12), fill=SOFT)

    start_x, end_x, gap = 110, 768, 12
    mw = (end_x - start_x) / 8
    for sys_i in range(2):
        top = 176 + sys_i * 118
        bottom = top + 4 * gap
        for i in range(5):
            d.line([16, top + i * gap, end_x, top + i * gap], fill=STAFF, width=2)
        draw_clef(d, 20, top, gap)
        d.text((74, top + 2), "4", font=font(SERIF_B, 23), fill=INK)
        d.text((74, top + 28), "4", font=font(SERIF_B, 23), fill=INK)
        for i in range(8):
            idx = sys_i * 8 + i
            if idx >= len(weeks):
                break
            w = weeks[idx]
            x0 = start_x + mw * i
            d.line([x0, top, x0, bottom], fill=STAFF, width=2)
            d.text((x0 + 4, top - 22), w["week"][5:], font=font(SERIF_I, 11), fill=SOFT)
            if idx >= shown:
                continue
            cx = x0 + mw / 2 + 7
            y = bottom - (w["commits"] / max_c) * (4 * gap + 20)
            color = FADED if w["commits"] <= 2 else ACCENT
            ly = top - 2 * gap
            while ly >= y - 4:  # linhas suplementares
                d.line([cx - 15, ly, cx + 15, ly], fill=STAFF, width=2)
                ly -= 2 * gap
            if w.get("merges"):  # apojatura dos merges
                gx, gy = cx - 23, min(bottom - 5, y + 14)
                d.line([gx + 5, gy, gx + 5, gy - 21], fill=SOFT, width=2)
                d.line([gx + 1, gy - 5, gx + 10, gy - 16], fill=SOFT, width=2)
                d.ellipse([gx - 6, gy - 4, gx + 6, gy + 4], fill=SOFT)
            up = y >= top + 2 * gap
            sx, sy = (cx + 9, y - 38) if up else (cx - 9, y + 38)
            d.line([sx, y, sx, sy], fill=color, width=3)
            if up:
                d.polygon([(sx, sy), (sx + 13, sy + 5), (sx + 11, sy + 17), (sx, sy + 10)], fill=color)
            else:
                d.polygon([(sx, sy), (sx - 13, sy - 5), (sx - 11, sy - 17), (sx, sy - 10)], fill=color)
            d.ellipse([cx - 10, y - 7, cx + 10, y + 7], fill=color)
            num = str(w["commits"])
            if y < top + 2:
                d.text((cx + 15, y - 8), num, font=font(SERIF_B, 13), fill=INK)
            else:
                centered(d, cx - 6 if up else cx, y - 30, num, font(SERIF_B, 13), INK)
            centered(d, cx, bottom + 8, dynamics(w["commits"], max_c), font(SERIF_BI, 14), ACCENT)
            hw = max(4, (mw - 22) * w["churn"] / max_churn)
            d.line([cx - hw / 2, bottom + 36, cx + hw / 2, bottom + 31], fill=SOFT, width=2)
            d.line([cx - hw / 2, bottom + 36, cx + hw / 2, bottom + 41], fill=SOFT, width=2)
        if sys_i == 1:  # barra final dupla
            d.line([end_x - 8, top, end_x - 8, bottom], fill=STAFF, width=2)
            d.line([end_x, top, end_x, bottom], fill=INK, width=6)

    cad = report["cadence"]
    hot = report["hot_files"][0] if report.get("hot_files") else {"path": "—", "touches": 0}
    line1 = (f"{report['total_commits']} commits · {report['merges']} merges "
             f"({report['merge_pct']:.1f}%) · higiene {report['hygiene']['score']:.2f}/100 "
             f"(nota {report['hygiene']['grade']}) · pico às {cad['peak_hour']:02d}h de {cad['peak_weekday']}")
    line2 = (f"arquivo mais quente: {hot['path']} ({hot['touches']} toques) · "
             f"{cad['commits_per_week']:.2f} commits/semana · {report.get('verdict', '')}")
    centered(d, 392, 384, line1, font(SERIF, 15), INK)
    size = 12
    while size > 9 and d.textlength(line2, font=font(SERIF_I, size)) > 740:
        size -= 1
    centered(d, 392, 408, line2, font(SERIF_I, size), SOFT)
    return sheet


def draw_metronome(d, angle_deg):
    """Metrônomo piramidal sobreposto ao canto da folha (pivô 724,126)."""
    d.polygon([(700, 10), (748, 10), (780, 138), (668, 138)],
              fill=METRO_WOOD, outline=(51, 32, 14), width=3)
    d.polygon([(700, 10), (724, 10), (724, 138), (668, 138)], fill=METRO_LIGHT)
    d.rectangle([662, 138, 786, 147], fill=(60, 38, 18))
    d.polygon([(712, 22), (736, 22), (744, 126), (704, 126)],
              fill=CREAM, outline=(51, 32, 14), width=2)
    for i, label in enumerate(["40", "60", "84", "108", "132"]):
        y = 40 + i * 20
        d.line([714 - i, y, 734 + i, y], fill=SOFT, width=1)
        centered(d, 724, y - 12, label, font(SERIF, 9), SOFT)
    pivot = (724, 126)
    ang = math.radians(angle_deg)
    tip = (pivot[0] + 96 * math.sin(ang), pivot[1] - 96 * math.cos(ang))
    d.line([pivot, tip], fill=INK, width=4)
    wx = pivot[0] + 76 * math.sin(ang)
    wy = pivot[1] - 76 * math.cos(ang)
    d.rectangle([wx - 13, wy - 8, wx + 13, wy + 8], fill=GOLD, outline=(51, 32, 14), width=2)
    d.ellipse([pivot[0] - 6, pivot[1] - 6, pivot[0] + 6, pivot[1] + 6], fill=INK)
    d.ellipse([pivot[0] - 2, pivot[1] - 2, pivot[0] + 2, pivot[1] + 2], fill=GOLD)


def draw_frame(report, progress, phase):
    img = Image.new("RGB", (W, H), WOOD_DARK)
    d = ImageDraw.Draw(img)
    for x in range(0, W, 118):  # tábuas do tampo
        d.rectangle([x, 0, x + 3, H], fill=WOOD_LINE)
    shown = progress * len(report["weeks"])
    sheet = draw_sheet(report, shown).rotate(
        0.4, resample=Image.BICUBIC, fillcolor=WOOD_DARK)
    img.paste(sheet, (18, 14))
    draw_metronome(ImageDraw.Draw(img), 25 * math.sin(phase))
    return img


def main():
    report = load_report()
    ASSETS.mkdir(exist_ok=True)
    frames = []
    total = 36
    for i in range(total):
        progress = min(1.0, (i + 1) / 24)  # compassos entram, depois sustenta
        phase = i * (2 * math.pi / 12)
        frames.append(draw_frame(report, progress, phase))
    pal = [f.quantize(colors=160, method=Image.MEDIANCUT) for f in frames]
    pal[0].save(
        ASSETS / "demo.gif", save_all=True, append_images=pal[1:],
        duration=100, loop=0, optimize=True,
    )
    print_frame = draw_frame(report, 1.0, math.pi / 4)
    print_frame.save(ASSETS / "print.png")
    print(f"demo.gif ({len(frames)} quadros) e print.png gerados em {ASSETS} ({W}x{H})")


if __name__ == "__main__":
    main()
