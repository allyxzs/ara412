#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) com PIL.

Os números vêm da própria demo (`bin/ara412 demo --json`), para o GIF
nunca divergir do programa. A cena é a partitura do Ritmo: as notas
(uma por semana) entram em sequência enquanto o metrônomo oscila.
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
PAPER = (247, 241, 227)
INK = (46, 36, 24)
SOFT = (107, 87, 50)
LINE = (138, 109, 59)
ACCENT = (122, 59, 30)
BAR = (217, 196, 154)
FADED = (160, 139, 95)
WOOD = (124, 79, 39)
GOLD = (201, 162, 39)

SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"
SANS = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MUSIC = "/usr/share/fonts/truetype/noto/NotoMusic-Regular.ttf"  # clave 𝄞; sem ela, cai p/ serifada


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
        return {
            "total_commits": 148, "merges": 10, "merge_pct": 6.8,
            "hygiene": {"score": 89.80, "grade": "B"},
            "cadence": {"commits_per_week": 9.42, "peak_hour": 11, "peak_weekday": "quarta"},
            "weeks": [{"week": f"2026-W{2+i:02d}", "commits": c, "churn": c * 150}
                      for i, c in enumerate(weeks)],
            "hot_files": [{"path": "web/app.js", "touches": 38}],
        }


def draw_metronome(d, cx, top, angle_deg):
    # Caixa trapezoidal de madeira, face clara, pêndulo com peso dourado.
    d.polygon([(cx - 26, top), (cx + 26, top), (cx + 46, top + 132), (cx - 46, top + 132)],
              fill=WOOD, outline=INK, width=2)
    d.rectangle([cx - 13, top + 14, cx + 13, top + 118], fill=(243, 232, 207), outline=INK)
    for i in range(5):
        y = top + 26 + i * 20
        d.line([cx - 9, y, cx + 9, y], fill=SOFT, width=1)
    pivot = (cx, top + 122)
    ang = math.radians(angle_deg)
    tip = (pivot[0] + 104 * math.sin(ang), pivot[1] - 104 * math.cos(ang))
    d.line([pivot, tip], fill=INK, width=4)
    wx = pivot[0] + 84 * math.sin(ang)
    wy = pivot[1] - 84 * math.cos(ang)
    d.rectangle([wx - 13, wy - 8, wx + 13, wy + 8], fill=GOLD, outline=INK, width=2)
    d.ellipse([pivot[0] - 5, pivot[1] - 5, pivot[0] + 5, pivot[1] + 5], fill=INK)


def draw_frame(report, progress, phase):
    img = Image.new("RGB", (W, H), PAPER)
    d = ImageDraw.Draw(img)
    d.rectangle([12, 12, W - 13, H - 13], outline=LINE, width=2)

    d.text((44, 34), "ARA 412 — Ritmo", font=font(SERIF_B, 40), fill=INK)
    d.text((46, 86), "o histórico, no compasso", font=font(SERIF_I, 20), fill=SOFT)
    d.text((46, 116), "saúde do Git local · demo sintética determinística",
           font=font(SERIF, 15), fill=SOFT)

    angle = 26 * math.sin(phase)
    draw_metronome(d, 726, 30, angle)
    bpm = max(40, min(160, round(report["cadence"]["commits_per_week"] * 9)))
    label = f"andamento {bpm}"
    d.text((726 - d.textlength(label, font=font(SERIF_I, 15)) / 2, 172),
           label, font=font(SERIF_I, 15), fill=SOFT)

    weeks = report["weeks"]
    left, right, staff_y, gap = 96, 772, 226, 22
    max_c = max(1, max(w["commits"] for w in weeks))
    max_churn = max(1, max(w["churn"] for w in weeks))
    step = (right - left) / max(1, len(weeks))
    shown = max(0.0, min(1.0, progress)) * len(weeks)

    # Barras de churn atrás da pauta.
    for i, w in enumerate(weeks):
        if i >= shown:
            break
        bh = 138 * w["churn"] / max_churn
        x = left + step * i + step * 0.22
        base = staff_y + 4 * gap + 40
        d.rectangle([x, base - bh, x + step * 0.56, base], fill=BAR)
    # Cinco linhas da pauta + clave + compasso.
    for i in range(5):
        y = staff_y + i * gap
        d.line([left - 40, y, right + 8, y], fill=(74, 58, 34), width=2)
    d.text((40, staff_y - 6), "𝄞", font=font(MUSIC, 92), fill=INK)
    d.text((left - 14, staff_y + 6), "4", font=font(SERIF_B, 28), fill=INK)
    d.text((left - 14, staff_y + 42), "4", font=font(SERIF_B, 28), fill=INK)
    # Notas, uma por semana.
    for i, w in enumerate(weeks):
        if i >= shown:
            break
        x = left + step * i + step / 2 + 16
        y = staff_y + 4 * gap - (w["commits"] / max_c) * (4 * gap + 42)
        color = FADED if w["commits"] <= 2 else ACCENT
        d.line([x + 9, y, x + 9, y - 40], fill=color, width=3)
        d.polygon([(x + 9, y - 40), (x + 23, y - 34), (x + 21, y - 20), (x + 9, y - 28)], fill=color)
        d.ellipse([x - 10, y - 7, x + 10, y + 7], fill=color)
        num = str(w["commits"])
        d.text((x - d.textlength(num, font=font(SERIF_B, 14)) / 2, staff_y + 4 * gap + 48),
               num, font=font(SERIF_B, 14), fill=INK)
        wk = w["week"][5:]
        d.text((x - d.textlength(wk, font=font(MONO, 10)) / 2, staff_y + 4 * gap + 68),
               wk, font=font(MONO, 10), fill=SOFT)
    # Barra final dupla.
    d.line([right + 4, staff_y, right + 4, staff_y + 4 * gap], fill=(74, 58, 34), width=2)
    d.line([right + 11, staff_y, right + 11, staff_y + 4 * gap], fill=(74, 58, 34), width=5)

    # Rodapé com os números reais da demo.
    cad = report["cadence"]
    hot = report["hot_files"][0] if report.get("hot_files") else {"path": "—", "touches": 0}
    line1 = (f"{report['total_commits']} commits · {report['merges']} merges "
             f"({report['merge_pct']:.1f}%) · higiene {report['hygiene']['score']:.2f}/100 "
             f"(nota {report['hygiene']['grade']}) · pico às {cad['peak_hour']:02d}h de {cad['peak_weekday']}")
    line2 = (f"arquivo mais quente: {hot['path']} ({hot['touches']} toques) · "
             f"{cad['commits_per_week']:.2f} commits/semana · 127.0.0.1:4120")
    for j, line in enumerate((line1, line2)):
        f = font(SERIF, 16) if j == 0 else font(SERIF_I, 14)
        d.text(((W - d.textlength(line, font=f)) / 2, 404 + j * 23), line, font=f, fill=INK if j == 0 else SOFT)
    return img


def main():
    report = load_report()
    ASSETS.mkdir(exist_ok=True)
    frames = []
    total = 32
    for i in range(total):
        progress = min(1.0, (i + 1) / 22)  # notas entram, depois sustenta
        phase = i * (2 * math.pi / 12)
        frames.append(draw_frame(report, progress, phase))
    frames[0].save(
        ASSETS / "demo.gif", save_all=True, append_images=frames[1:],
        duration=110, loop=0, optimize=True,
    )
    print_frame = draw_frame(report, 1.0, math.pi / 5)
    print_frame.save(ASSETS / "print.png")
    print(f"demo.gif ({len(frames)} quadros) e print.png gerados em {ASSETS} ({W}x{H})")


if __name__ == "__main__":
    main()
