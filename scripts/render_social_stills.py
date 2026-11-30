#!/usr/bin/env python3
"""Extra social stills: LinkedIn post, Twitter/X header, square avatar, trust card."""
from __future__ import annotations

from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

OUT = Path(__file__).resolve().parents[1] / "docs" / "media" / "social"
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
    for x in range(0, w, 32):
        d.line([(x, 0), (x, h)], fill=LINE)
    for y in range(0, h, 32):
        d.line([(0, y), (w, y)], fill=LINE)
    return im, d


def save(im, name):
    OUT.mkdir(parents=True, exist_ok=True)
    path = OUT / name
    im.save(path, quality=92)
    print(path)


def main():
    # LinkedIn / blog 1200x627
    im, d = base(1200, 627)
    d.text((64, 180), "Pomra", font=font(72, True), fill=INK)
    d.text((64, 280), "Webhook truth before money moves.", font=font(32), fill=MUTE)
    d.rectangle([64, 360, 280, 364], fill=PASS)
    d.text((64, 400), "CLI  ·  Evidence → Verdict  ·  Not a gateway", font=font(22), fill=MUTE)
    save(im, "linkedin-cover.jpg")

    # X/Twitter header 1500x500
    im, d = base(1500, 500)
    d.text((80, 160), "Pomra", font=font(80, True), fill=INK)
    d.text((80, 270), "HTTP 200 ≠ paid", font=font(36), fill=PASS)
    d.text((80, 340), "Local · Optional-first · Iran + foreign dialects", font=font(24), fill=MUTE)
    save(im, "x-header.jpg")

    # Square avatar 1024
    im, d = base(1024, 1024)
    d.text((200, 380), "PT", font=font(220, True), fill=INK)
    d.rectangle([360, 680, 664, 692], fill=PASS)
    d.text((300, 740), "Pomra", font=font(40, True), fill=MUTE)
    save(im, "avatar-1024.jpg")

    # Trust card — human voice
    im, d = base(1080, 1080)
    d.text((72, 120), "Why trust this?", font=font(48, True), fill=INK)
    bullets = [
        "We publish FAIL demos on purpose",
        "Missing evidence never becomes PASS",
        "Kafka / SaaS / gateways stay optional",
        "Shoppers never touch this CLI",
        "Real people: ghourchiani.ir",
        "EN + FA docs, same truth",
    ]
    for i, b in enumerate(bullets):
        d.text((72, 260 + i * 90), "▸  " + b, font=font(28), fill=PASS if i % 2 == 0 else INK)
    d.text((72, 920), "Humanized fintech tooling — not hype.", font=font(22), fill=MUTE)
    save(im, "trust-card.jpg")

    # Before/after meme strip
    im, d = base(1280, 640)
    d.rectangle([0, 0, 640, 640], fill=(18, 22, 20))
    d.text((80, 200), "BEFORE", font=font(36, True), fill=MUTE)
    d.text((80, 280), "Webhook returned 200", font=font(28), fill=INK)
    d.text((80, 340), "We credited the wallet.", font=font(28), fill=FAIL)
    d.text((720, 200), "AFTER", font=font(36, True), fill=MUTE)
    d.text((720, 280), "Evidence → Verdict", font=font(28), fill=INK)
    d.text((720, 340), "Replay caught. Exit 2.", font=font(28), fill=PASS)
    d.text((80, 520), "Pomra — share the red too.", font=font(24), fill=MUTE)
    save(im, "before-after.jpg")


if __name__ == "__main__":
    main()
