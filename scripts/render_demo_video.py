#!/usr/bin/env python3
"""Render a human, honest Pomra demo reel (no fake 100% vanity)."""
from __future__ import annotations

import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "docs" / "media"
FRAMES = OUT / "video" / "frames"
VIDEO = OUT / "video" / "pomra-demo-60s.mp4"
W, H, FPS = 1280, 720, 30

BG = (11, 15, 14)
INK = (232, 240, 236)
MUTE = (138, 163, 150)
PASS = (61, 214, 140)
FAIL = (255, 92, 92)
LINE = (28, 42, 36)


def font(size: int, bold: bool = False) -> ImageFont.FreeTypeFont:
    candidates = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationMono-Bold.ttf" if bold else "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
    ]
    for p in candidates:
        if Path(p).exists():
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(color=BG) -> tuple[Image.Image, ImageDraw.ImageDraw]:
    im = Image.new("RGB", (W, H), color)
    d = ImageDraw.Draw(im)
    # subtle grid
    for x in range(0, W, 40):
        d.line([(x, 0), (x, H)], fill=LINE)
    for y in range(0, H, 40):
        d.line([(0, y), (W, y)], fill=LINE)
    return im, d


def draw_center(d, text, y, f, fill=INK):
    bbox = d.textbbox((0, 0), text, font=f)
    tw = bbox[2] - bbox[0]
    d.text(((W - tw) / 2, y), text, font=f, fill=fill)


def scene_hold(draw_fn, seconds: float, start_idx: int) -> int:
    n = int(seconds * FPS)
    for i in range(n):
        im = draw_fn(i / max(n - 1, 1))
        im.save(FRAMES / f"f{start_idx + i:05d}.png")
    return start_idx + n


def main() -> None:
    FRAMES.mkdir(parents=True, exist_ok=True)
    for old in FRAMES.glob("*.png"):
        old.unlink()

    f_title = font(64, True)
    f_sub = font(28)
    f_body = font(26)
    f_small = font(20)
    f_huge = font(120, True)
    idx = 0

    def s1(t):
        im, d = frame()
        draw_center(d, "Pomra", 220, f_title)
        draw_center(d, "HTTP 200 is not proof of payment truth.", 320, f_sub, MUTE)
        draw_center(d, "A local CLI. Not a gateway. Not SaaS.", 380, f_small, MUTE)
        d.rectangle([W // 2 - 60, 430, W // 2 + 60, 434], fill=PASS)
        return im

    def s2(t):
        im, d = frame()
        draw_center(d, "What we actually test", 140, f_sub, MUTE)
        lines = [
            "forged signatures",
            "replay after success",
            "concurrent duplicates",
            "amount tampering",
            "Iran verify_api (confirm-before-trust)",
        ]
        for i, line in enumerate(lines):
            alpha = 1 if t > i * 0.15 else 0.35
            fill = PASS if alpha > 0.9 else MUTE
            draw_center(d, "·  " + line, 220 + i * 50, f_body, fill)
        return im

    def s3(t):
        # intentional FAIL — human honesty
        im, d = frame()
        draw_center(d, "Demo includes a buggy control", 120, f_sub, MUTE)
        draw_center(d, "FAIL", 250, f_huge, FAIL)
        draw_center(d, "exit 2  ·  double-credit caught", 420, f_body, INK)
        draw_center(d, "We show red on purpose — vanity 100 is not trust.", 490, f_small, MUTE)
        return im

    def s4(t):
        im, d = frame()
        draw_center(d, "POMRA SCOREBOARD", 100, f_sub, MUTE)
        # box
        d.rectangle([220, 180, 1060, 480], outline=LINE, width=3)
        draw_center(d, "Score   79 / 100     Grade  C", 230, f_title, INK)
        # bar
        bar_x, bar_y, bar_w = 300, 340, 680
        d.rectangle([bar_x, bar_y, bar_x + bar_w, bar_y + 18], fill=LINE)
        fill_w = int(bar_w * 0.79)
        d.rectangle([bar_x, bar_y, bar_x + fill_w, bar_y + 18], fill=PASS)
        draw_center(d, "PASS 6   FAIL 1   INC 0", 400, f_body, MUTE)
        draw_center(d, "Shareable. CI artifact. LinkedIn-pasteable.", 520, f_small, MUTE)
        return im

    def s5(t):
        im, d = frame()
        draw_center(d, "Human rules", 140, f_title)
        rules = [
            "Nothing mandatory — Kafka stays optional",
            "Missing evidence ≠ PASS",
            "Shoppers never see this tool",
            "EN + FA docs · real maintainer channels",
        ]
        for i, r in enumerate(rules):
            draw_center(d, r, 250 + i * 55, f_body, INK if t > i * 0.12 else MUTE)
        return im

    def s6(t):
        im, d = frame()
        draw_center(d, "Try it", 200, f_title)
        draw_center(d, "pomra wow", 300, f_sub, PASS)
        draw_center(d, "pomra init   ·   docs/INDEX.md", 370, f_body, MUTE)
        draw_center(d, "ghourchiani.ir  ·  github.com/BTF-Kabir-2020", 480, f_small, MUTE)
        return im

    idx = scene_hold(s1, 6, idx)
    idx = scene_hold(s2, 10, idx)
    idx = scene_hold(s3, 10, idx)
    idx = scene_hold(s4, 12, idx)
    idx = scene_hold(s5, 10, idx)
    idx = scene_hold(s6, 8, idx)

    VIDEO.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        "ffmpeg", "-y",
        "-framerate", str(FPS),
        "-i", str(FRAMES / "f%05d.png"),
        "-c:v", "libx264",
        "-pix_fmt", "yuv420p",
        "-crf", "20",
        "-movflags", "+faststart",
        str(VIDEO),
    ]
    subprocess.check_call(cmd)
    print("wrote", VIDEO, "frames", idx)


if __name__ == "__main__":
    main()
