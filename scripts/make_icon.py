"""Build the TiredVPN application icon and favicon from one vector-like design."""

from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFilter


ROOT = Path(__file__).resolve().parents[1]
SIZE = 1024


def gradient(size, c1, c2, angle=0.55):
    w, h = size
    x = np.linspace(0, 1, w, dtype=np.float32)[None, :]
    y = np.linspace(0, 1, h, dtype=np.float32)[:, None]
    t = np.clip(x * angle + y * (1 - angle), 0, 1)
    a = np.array(c1, dtype=np.float32)
    b = np.array(c2, dtype=np.float32)
    arr = a[None, None, :] * (1 - t[..., None]) + b[None, None, :] * t[..., None]
    return Image.fromarray(np.uint8(np.clip(arr, 0, 255)), "RGBA")


def rounded_mask(size, radius):
    mask = Image.new("L", size, 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, size[0] - 1, size[1] - 1), radius=radius, fill=255)
    return mask


def glow(canvas, box, color, blur):
    layer = Image.new("RGBA", canvas.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).ellipse(box, fill=color)
    layer = layer.filter(ImageFilter.GaussianBlur(blur))
    canvas.alpha_composite(layer)


def build():
    canvas = gradient((SIZE, SIZE), (13, 14, 26, 255), (29, 23, 55, 255)).convert("RGBA")
    glow(canvas, (570, -170, 1130, 390), (255, 146, 93, 95), 120)
    glow(canvas, (-240, 400, 500, 1140), (94, 83, 220, 100), 150)
    glow(canvas, (180, 740, 880, 1300), (48, 128, 151, 62), 150)

    # Fine dot grid gives the dark tile some depth without adding noise at 16px.
    dots = Image.new("RGBA", canvas.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(dots)
    for yy in range(0, SIZE, 38):
        for xx in range(0, SIZE, 38):
            d.ellipse((xx, yy, xx + 3, yy + 3), fill=(255, 255, 255, 16))
    canvas.alpha_composite(dots)

    shape_mask = rounded_mask((SIZE, SIZE), 224)
    canvas.putalpha(shape_mask)
    border = Image.new("RGBA", canvas.size, (0, 0, 0, 0))
    ImageDraw.Draw(border).rounded_rectangle((8, 8, SIZE - 9, SIZE - 9), radius=216, outline=(255, 255, 255, 45), width=7)
    canvas.alpha_composite(border)

    # Soft floating shadow behind the warm brand tile.
    shadow = Image.new("RGBA", canvas.size, (0, 0, 0, 0))
    ImageDraw.Draw(shadow).rounded_rectangle((248, 262, 820, 842), radius=170, fill=(0, 0, 0, 150))
    shadow = shadow.filter(ImageFilter.GaussianBlur(34))
    canvas.alpha_composite(shadow)

    tile_size = 560
    tile_xy = (232, 222)
    tile = gradient((tile_size, tile_size), (255, 203, 140, 255), (255, 117, 99, 255), angle=0.64)
    glow(tile, (-90, -140, 360, 200), (255, 238, 196, 105), 65)
    tile.putalpha(rounded_mask((tile_size, tile_size), 146))
    canvas.alpha_composite(tile, tile_xy)

    draw = ImageDraw.Draw(canvas)
    ink = (27, 20, 32, 255)
    # Stylised T mark: a broad top bar and a strong vertical stem.
    draw.rounded_rectangle((318, 332, 706, 424), radius=36, fill=ink)
    draw.rounded_rectangle((466, 402, 558, 700), radius=31, fill=ink)

    # A small "+" badge is the "connect" accent from the product UI.
    cx, cy, r = 650, 642, 64
    draw.ellipse((cx - r, cy - r, cx + r, cy + r), fill=ink)
    line_color = (255, 192, 136, 255)
    draw.rounded_rectangle((cx - 31, cy - 9, cx + 31, cy + 9), radius=8, fill=line_color)
    draw.rounded_rectangle((cx - 9, cy - 31, cx + 9, cy + 31), radius=8, fill=line_color)

    return canvas


def write_svg(path):
    path.write_text(
        """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
<defs>
  <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#13152a"/><stop offset="1" stop-color="#211b3a"/></linearGradient>
  <radialGradient id="glow" cx=".86" cy=".08" r=".8"><stop stop-color="#ff9b6a" stop-opacity=".55"/><stop offset="1" stop-color="#ff9b6a" stop-opacity="0"/></radialGradient>
  <linearGradient id="tile" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#ffd094"/><stop offset="1" stop-color="#ff7563"/></linearGradient>
</defs>
<rect width="48" height="48" rx="11" fill="url(#bg)"/>
<rect width="48" height="48" rx="11" fill="url(#glow)"/>
<rect x="11" y="10.5" width="26" height="27" rx="7" fill="url(#tile)"/>
<rect x="15" y="15.6" width="18" height="4.4" rx="1.7" fill="#1b1420"/>
<rect x="22" y="19" width="4.3" height="13.6" rx="1.5" fill="#1b1420"/>
<circle cx="31.2" cy="30.8" r="3.4" fill="#1b1420"/>
<path d="M31.2 29.2v3.2M29.6 30.8h3.2" stroke="#ffc18a" stroke-width="1.1" stroke-linecap="round"/>
</svg>
""",
        encoding="utf-8",
    )


def main():
    icon = build()
    build_dir = ROOT / "build"
    icon_dir = ROOT / "frontend" / "dist" / "assets"
    icon_dir.mkdir(parents=True, exist_ok=True)
    icon.save(build_dir / "appicon.png")
    icon.save(build_dir / "windows" / "icon.ico", format="ICO", sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)])
    # A compact PNG is used by the tray library if an ICO decoder is unavailable.
    icon.resize((256, 256), Image.Resampling.LANCZOS).save(icon_dir / "icon.png")
    write_svg(icon_dir / "icon.svg")
    print("icon written:", build_dir / "windows" / "icon.ico")


if __name__ == "__main__":
    main()
