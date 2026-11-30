#!/usr/bin/env python3
"""Pomra launch pack: carousel stills + short vertical + mid horizontal videos."""
from __future__ import annotations

import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
SOCIAL = ROOT / "docs" / "media" / "social"
CAROUSEL = SOCIAL / "carousel"
VIDEO = ROOT / "docs" / "media" / "video"
FRAMES = VIDEO / "frames_short"

BG, INK, MUTE, PASS, FAIL, LINE = (
    (11, 15, 14),
    (232, 240, 236),
    (138, 163, 150),
    (61, 214, 140),
    (255, 92, 92),
    (28, 42, 36),
)


def font(size: int, bold: bool = False):
    p = (
        "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"
        if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
    )
    return ImageFont.truetype(p, size) if Path(p).exists() else ImageFont.load_default()


def base(w, h):
    im = Image.new("RGB", (w, h), BG)
    d = ImageDraw.Draw(im)
    step = 36 if min(w, h) < 900 else 40
    for x in range(0, w, step):
        d.line([(x, 0), (x, h)], fill=LINE)
    for y in range(0, h, step):
        d.line([(0, y), (w, y)], fill=LINE)
    return im, d


def center(d, text, y, f, fill=INK, w=1080):
    bbox = d.textbbox((0, 0), text, font=f)
    tw = bbox[2] - bbox[0]
    d.text(((w - tw) / 2, y), text, font=f, fill=fill)


def save(im, path: Path):
    path.parent.mkdir(parents=True, exist_ok=True)
    im.save(path, quality=92)
    print(path)


def stills():
    # --- IG / LinkedIn carousel 1080² ---
    slides = [
        ("01-hook.jpg", "Pomra", "HTTP 200 is not paid.", MUTE),
        ("02-what.jpg", "What it does", "Evidence → Verdict\nfor payment webhooks", INK),
        ("03-fail.jpg", "We show FAIL", "exit 2 · double-credit caught\nvanity 100 is not trust", FAIL),
        ("04-score.jpg", "Scoreboard", "Shareable grade · CI artifact\nnot a marketing meter", PASS),
        ("05-rules.jpg", "Human rules", "optional-first\nmissing evidence ≠ PASS\nshoppers never see this CLI", INK),
        ("06-cta.jpg", "Try it", "pomra wow\ndocs on GitHub", PASS),
    ]
    for name, title, body, accent in slides:
        im, d = base(1080, 1080)
        center(d, title, 320, font(56, True))
        d.rectangle([440, 400, 640, 404], fill=accent if accent != INK else PASS)
        for i, line in enumerate(body.split("\n")):
            center(d, line, 450 + i * 55, font(28), MUTE if i else INK)
        center(d, "Pomra · not a gateway", 980, font(20), MUTE)
        save(im, CAROUSEL / name)

    # --- YouTube thumbs 1280x720 ---
    for name, big, sub, color in [
        ("yt-thumb-fail.jpg", "FAIL on purpose", "Pomra demo · exit 2", FAIL),
        ("yt-thumb-wow.jpg", "pomra wow", "Evidence → Verdict in one binary", PASS),
        ("yt-thumb-explain.jpg", "HTTP 200 ≠ paid", "Local CLI · optional-first", INK),
    ]:
        im, d = base(1280, 720)
        center(d, big, 240, font(64, True), color, 1280)
        center(d, sub, 360, font(32), MUTE, 1280)
        center(d, "Pomra", 560, font(28, True), INK, 1280)
        save(im, SOCIAL / name)

    # --- LinkedIn single post 1200x627 variants ---
    im, d = base(1200, 627)
    d.text((64, 160), "We ship a FAIL demo.", font=font(48, True), fill=FAIL)
    d.text((64, 250), "Because vanity scores kill trust.", font=font(32), fill=INK)
    d.text((64, 360), "Pomra — Evidence → Verdict · local CLI", font=font(24), fill=MUTE)
    d.rectangle([64, 420, 280, 424], fill=PASS)
    save(im, SOCIAL / "linkedin-post-fail.jpg")

    im, d = base(1200, 627)
    d.text((64, 160), "Nothing mandatory.", font=font(48, True), fill=INK)
    d.text((64, 250), "Kafka, Redis, SaaS — stay optional.", font=font(32), fill=MUTE)
    d.text((64, 360), "pomra doctor  →  planned: 0", font=font(28), fill=PASS)
    save(im, SOCIAL / "linkedin-post-optional.jpg")

    # --- IG story / Reels cover 1080x1920 ---
    im, d = base(1080, 1920)
    center(d, "Pomra", 700, font(72, True))
    center(d, "Short version", 820, font(36), MUTE)
    center(d, "HTTP 200 ≠ paid", 960, font(40, True), PASS)
    center(d, "swipe / watch", 1600, font(24), MUTE)
    save(im, SOCIAL / "ig-reel-cover.jpg")

    # --- GitHub social banner 1280x640 ---
    im, d = base(1280, 640)
    d.text((72, 200), "Pomra", font=font(72, True), fill=INK)
    d.text((72, 300), "Payment webhook security testing CLI", font=font(28), fill=MUTE)
    d.text((72, 380), "Evidence → Verdict · exit 0/1/2/3 · optional-first", font=font(22), fill=PASS)
    save(im, SOCIAL / "github-social.jpg")


def short_video():
    """~18s vertical 1080x1920 for Reels / Shorts / TikTok-style."""
    W, H, FPS = 1080, 1920, 30
    FRAMES.mkdir(parents=True, exist_ok=True)
    for old in FRAMES.glob("*.png"):
        old.unlink()

    f_title, f_sub, f_body = font(64, True), font(36), font(28)
    scenes = []

    def hold(draw_fn, seconds):
        n = int(seconds * FPS)
        scenes.append((draw_fn, n))

    def s1(_t):
        im, d = base(W, H)
        center(d, "Pomra", 720, f_title, w=W)
        center(d, "HTTP 200 ≠ paid", 860, f_sub, PASS, w=W)
        return im

    def s2(_t):
        im, d = base(W, H)
        center(d, "Local CLI", 700, f_title, w=W)
        center(d, "Not a gateway · not SaaS", 840, f_body, MUTE, w=W)
        center(d, "optional-first", 920, f_body, PASS, w=W)
        return im

    def s3(_t):
        im, d = base(W, H)
        center(d, "FAIL", 700, font(120, True), FAIL, w=W)
        center(d, "on purpose", 880, f_sub, INK, w=W)
        center(d, "exit 2 · double-credit", 1000, f_body, MUTE, w=W)
        return im

    def s4(_t):
        im, d = base(W, H)
        center(d, "pomra wow", 780, f_title, PASS, w=W)
        center(d, "Evidence → Verdict", 920, f_sub, MUTE, w=W)
        return im

    hold(s1, 4)
    hold(s2, 4)
    hold(s3, 5)
    hold(s4, 5)

    idx = 0
    for draw_fn, n in scenes:
        for i in range(n):
            im = draw_fn(i / max(n - 1, 1))
            im.save(FRAMES / f"s{idx:05d}.png")
            idx += 1

    out = VIDEO / "pomra-short-18s-9x16.mp4"
    subprocess.check_call(
        [
            "ffmpeg", "-y", "-framerate", str(FPS),
            "-i", str(FRAMES / "s%05d.png"),
            "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20",
            "-movflags", "+faststart", str(out),
        ]
    )
    print("wrote", out, "frames", idx)

    # 30s landscape hybrid cut from long demo if exists, else render quick
    long_src = VIDEO / "pomra-demo-60s.mp4"
    mid = VIDEO / "pomra-mid-30s-16x9.mp4"
    if long_src.exists():
        subprocess.check_call(
            [
                "ffmpeg", "-y", "-i", str(long_src),
                "-t", "30", "-c:v", "libx264", "-pix_fmt", "yuv420p",
                "-crf", "20", "-movflags", "+faststart", str(mid),
            ]
        )
        print("wrote", mid)
    # square 1:1 short for feed
    sq_frames = VIDEO / "frames_square"
    sq_frames.mkdir(parents=True, exist_ok=True)
    for old in sq_frames.glob("*.png"):
        old.unlink()
    SW = 1080
    idx = 0
    for draw_fn, n in scenes:
        # reuse vertical scenes cropped conceptually as centered square content
        for i in range(max(1, n // 2)):
            im = Image.new("RGB", (SW, SW), BG)
            d = ImageDraw.Draw(im)
            for x in range(0, SW, 36):
                d.line([(x, 0), (x, SW)], fill=LINE)
            for y in range(0, SW, 36):
                d.line([(0, y), (SW, y)], fill=LINE)
            # simple text per scene index
            labels = [
                ("Pomra", "HTTP 200 ≠ paid"),
                ("Local CLI", "not a gateway"),
                ("FAIL", "exit 2 on purpose"),
                ("pomra wow", "Evidence → Verdict"),
            ]
            # map by which scene
            si = 0
            if draw_fn is s2:
                si = 1
            elif draw_fn is s3:
                si = 2
            elif draw_fn is s4:
                si = 3
            a, b = labels[si]
            center(d, a, 400, font(56, True), PASS if si == 3 else (FAIL if si == 2 else INK), SW)
            center(d, b, 500, font(28), MUTE, SW)
            im.save(sq_frames / f"q{idx:05d}.png")
            idx += 1
    sq = VIDEO / "pomra-short-12s-1x1.mp4"
    subprocess.check_call(
        [
            "ffmpeg", "-y", "-framerate", "24",
            "-i", str(sq_frames / "q%05d.png"),
            "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20",
            "-movflags", "+faststart", str(sq),
        ]
    )
    print("wrote", sq, "frames", idx)


if __name__ == "__main__":
    stills()
    short_video()
