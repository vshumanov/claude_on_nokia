#!/usr/bin/env python3
"""
Draws the Heimdall mark (a gold Gjallarhorn on a deep-blue rounded square) with
Pillow. The horn is one filled polygon between two edge curves (HORN_L / HORN_R),
the same integer per-1000 geometry the on-device Logo.java fills as a triangle
strip.

  make_art.py icon OUT.png          46x48 MIDlet icon (transparent), packaged in the JAR
  make_art.py logo OUT.png [SIZE]   large logo for README / social posts

Supersampled 8x and downscaled for smooth edges. Deterministic output: the
PNG is written here with Python's own zlib (level 9), not by Pillow, whose
builds compress with different zlib code on different platforms (same
pixels, other bytes: the JAR's checksum differed between a Mac and GitHub's
Linux). The geometry is baked integer constants (no float math at build time),
so a clean rebuild yields identical bytes.
"""
import struct
import sys
import zlib

from PIL import Image, ImageDraw

DEEPBLUE = (0x0A, 0x1F, 0x44, 255)   # Logo.DEEPBLUE
GOLD = (0xF2, 0xC4, 0x5A, 255)       # Logo.GOLD
TILE_H, RADIUS = 969, 190            # per 1000 of the width, as in Logo.java

# Gjallarhorn edges, per 1000 of the tile's width (top-left of the tile = 0,0),
# fitted inside the tile with padding. Identical to Logo.java's HORN_L/HORN_R.
HORN_L = [(337, 330), (364, 328), (390, 333), (413, 345), (432, 362), (449, 381),
          (464, 402), (477, 424), (488, 448), (496, 474), (501, 500), (504, 527),
          (504, 555), (501, 583), (495, 610), (486, 637), (474, 663), (460, 688),
          (442, 712), (423, 733), (400, 753), (376, 771), (350, 785)]
HORN_R = [(464, 92), (498, 130), (528, 168), (557, 204), (585, 241), (609, 279),
          (628, 320), (644, 362), (655, 405), (661, 448), (663, 492), (660, 536),
          (653, 578), (641, 620), (626, 660), (606, 697), (583, 733), (557, 765),
          (527, 795), (495, 821), (461, 843), (424, 862), (387, 877)]


def mark(draw, x0, y0, s, bg=DEEPBLUE, ink=GOLD):
    """The tile (width s) at origin (x0, y0) with the horn filled on top."""
    th = s * TILE_H / 1000
    draw.rounded_rectangle([x0, y0, x0 + s, y0 + th], radius=s * RADIUS / 1000, fill=bg)
    poly = HORN_L + HORN_R[::-1]
    draw.polygon([(x0 + x * s / 1000, y0 + y * s / 1000) for x, y in poly], fill=ink)


def render(w, h, ss=8):
    """A w x h RGBA image, the tile spanning the full width, centred vertically."""
    big = Image.new("RGBA", (w * ss, h * ss), (0, 0, 0, 0))
    d = ImageDraw.Draw(big)
    s = w * ss
    th = s * TILE_H / 1000
    mark(d, 0, (h * ss - th) / 2, s)
    return big.resize((w, h), Image.LANCZOS)


def write_png(img, out):
    """An RGBA PNG with no ancillary chunks, image data compressed by zlib."""
    img = img.convert("RGBA")
    w, h = img.size
    px = img.tobytes()
    raw = b"".join(b"\x00" + px[y * w * 4:(y + 1) * w * 4] for y in range(h))  # filter 0 per row

    def chunk(kind, data):
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xFFFFFFFF)

    with open(out, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 6, 0, 0, 0))
                + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b""))


def main():
    kind, out = sys.argv[1], sys.argv[2]
    if kind == "icon":
        img = render(46, 48)
    elif kind == "logo":
        size = int(sys.argv[3]) if len(sys.argv) > 3 else 512
        img = render(size, size)
    else:
        sys.exit("usage: make_art.py icon|logo OUT [SIZE]")
    write_png(img, out)


if __name__ == "__main__":
    main()
