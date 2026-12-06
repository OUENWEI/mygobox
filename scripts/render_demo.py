#!/usr/bin/env python3
"""Render the README demo GIF and social preview from the recorded output."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "docs" / "assets"
ASSETS.mkdir(parents=True, exist_ok=True)
OUTPUT = (ASSETS / "demo-output.txt").read_text().strip().splitlines()
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
SANS = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"

BG = "#0d1117"
BAR = "#161b22"
FG = "#c9d1d9"
DIM = "#8b949e"
GREEN = "#3fb950"
ORANGE = "#f0883e"
BLUE = "#58a6ff"
RED = "#ff7b72"
YELLOW = "#e3b341"

W, H = 1000, 520
mono = ImageFont.truetype(MONO, 22)
mono_small = ImageFont.truetype(MONO, 17)
sans_big = ImageFont.truetype(SANS, 34)
sans = ImageFont.truetype(SANS, 20)

def base():
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img)
    d.rectangle((0, 0, W, 38), fill=BAR)
    for i, color in enumerate((RED, YELLOW, GREEN)):
        d.ellipse((18 + i * 24, 12, 32 + i * 24, 26), fill=color)
    d.text((110, 9), "mygobox demo", font=mono_small, fill=DIM)
    return img, d

def cursor(d, x, y):
    d.rectangle((x, y + 2, x + 12, y + 26), fill=FG)

def save_gif():
    command = "sudo /tmp/mygobox-basic -bin /tmp/mygobox-hello"
    frames = []
    # typing
    for n in range(0, len(command) + 1, 2):
        img, d = base()
        d.text((34, 70), "$", font=mono, fill=GREEN)
        d.text((58, 70), command[:n], font=mono, fill=FG)
        cursor(d, 58 + d.textlength(command[:n], font=mono), 70)
        frames.append(img)
    for _ in range(6):
        img, d = base()
        d.text((34, 70), "$", font=mono, fill=GREEN)
        d.text((58, 70), command, font=mono, fill=FG)
        cursor(d, 58 + d.textlength(command, font=mono), 70)
        frames.append(img)
    # output
    for n in range(1, len(OUTPUT) + 1):
        img, d = base()
        d.text((34, 70), "$", font=mono, fill=GREEN)
        d.text((58, 70), command, font=mono, fill=FG)
        y = 118
        for line in OUTPUT[:n]:
            color = GREEN if line.startswith("verdict=") else FG
            d.text((58, y), line, font=mono_small, fill=color)
            y += 30
        frames.append(img)
    # stats card
    stats = [
        ("startup", "4.2 ms"),
        ("extra memory", "4.1 MiB"),
        ("cpu / 200 ms", "4.9 ms"),
        ("throughput", "130.7 noop/s"),
    ]
    for n in range(0, len(stats) + 1):
        img, d = base()
        d.text((34, 70), "$", font=mono, fill=GREEN)
        d.text((58, 70), command, font=mono, fill=FG)
        y = 118
        for line in OUTPUT:
            color = GREEN if line.startswith("verdict=") else FG
            d.text((58, y), line, font=mono_small, fill=color)
            y += 28
        d.rounded_rectangle((58, 210, 942, 430), radius=14, outline="#30363d", width=2, fill="#111820")
        d.text((84, 232), "mygobox v0.1.0 · 8 vCPU snapshot", font=sans, fill=BLUE)
        for i, (k, v) in enumerate(stats[:n]):
            yy = 276 + i * 35
            d.text((84, yy), k, font=mono_small, fill=DIM)
            d.text((360, yy), v, font=mono_small, fill=ORANGE)
        d.text((84, 470), "pure Go · namespaces · cgroup v2 · seccomp", font=mono_small, fill=DIM)
        frames.append(img)
    for _ in range(14):
        frames.append(frames[-1].copy())
    frames[0].save(ASSETS / "demo.gif", save_all=True, append_images=frames[1:], duration=100, loop=0, optimize=True, disposal=2)
    print("wrote", ASSETS / "demo.gif", len(frames), "frames")

def save_social():
    img = Image.new("RGB", (1280, 640), BG)
    d = ImageDraw.Draw(img)
    d.rectangle((0, 0, 1280, 8), fill=ORANGE)
    big = ImageFont.truetype(SANS, 64)
    mid = ImageFont.truetype(SANS, 28)
    small = ImageFont.truetype(MONO, 24)
    d.text((72, 90), "mygobox", font=big, fill=FG)
    d.text((72, 180), "A small pure-Go execution sandbox", font=mid, fill=DIM)
    d.text((72, 260), "4.2 ms startup  ·  4.1 MiB extra RSS", font=small, fill=ORANGE)
    d.text((72, 305), "130.7 noop/s  ·  namespaces + cgroup v2 + seccomp", font=small, fill=GREEN)
    d.text((72, 400), "github.com/OUENWEI/mygobox", font=small, fill=BLUE)
    d.text((72, 500), "for semi-trusted code, OJ, and local AI tooling", font=mid, fill=FG)
    d.text((72, 565), "MIT · source + reproducible benchmark data", font=small, fill=DIM)
    img.save(ASSETS / "social-preview.png")
    print("wrote", ASSETS / "social-preview.png")

if __name__ == "__main__":
    save_gif()
    save_social()
