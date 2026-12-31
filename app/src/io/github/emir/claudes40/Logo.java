package io.github.emir.claudes40;

import javax.microedition.lcdui.Graphics;

/**
 * The Heimdall mark: a gold Gjallarhorn (Heimdall's horn) on a deep-blue
 * rounded square, drawn with primitives; no image asset is embedded. The horn
 * is filled as a triangle strip between two edge curves (HORN_L / HORN_R),
 * coords in 1/1000 of the tile's width (the tile is 0.969 as tall as wide).
 * tools/make_art.py fills the identical polygon for the MIDlet icon.
 */
final class Logo {

    static final int DEEPBLUE = 0x0A1F44;
    private static final int GOLD = 0xF2C45A;

    /** Tile height and corner radius, per 1000 of the width. */
    private static final int TILE_H = 969;
    private static final int RADIUS = 190;

    // Horn edges, x,y pairs per 1000 of the tile's width (top left = 0,0).
    private static final int[] HORN_L = {
        337, 330, 364, 328, 390, 333, 413, 345, 432, 362, 449, 381, 464, 402,
        477, 424, 488, 448, 496, 474, 501, 500, 504, 527, 504, 555, 501, 583,
        495, 610, 486, 637, 474, 663, 460, 688, 442, 712, 423, 733, 400, 753,
        376, 771, 350, 785
    };
    private static final int[] HORN_R = {
        464, 92, 498, 130, 528, 168, 557, 204, 585, 241, 609, 279, 628, 320,
        644, 362, 655, 405, 661, 448, 663, 492, 660, 536, 653, 578, 641, 620,
        626, 660, 606, 697, 583, 733, 557, 765, 527, 795, 495, 821, 461, 843,
        424, 862, 387, 877
    };
    private static final int SEGS = HORN_L.length / 2 - 1; // 22

    /** Segments of the horn strip revealed, for the splash grow animation. */
    static final int ALL = SEGS;

    private Logo() {
    }

    /**
     * @param cx,cy centre of the tile
     * @param size  tile width in pixels
     * @param scale percent, for animation (100 = rest)
     * @param parts horn segments drawn, 0..ALL in order (the splash grows the horn)
     */
    static void draw(Graphics g, int cx, int cy, int size, int scale, int parts) {
        int s = size * scale / 100;
        if (s < 4) {
            return;
        }
        int th = s * TILE_H / 1000;
        int x0 = cx - s / 2;
        int y0 = cy - th / 2;
        g.setColor(DEEPBLUE);
        roundRect(g, x0, y0, s, th, Math.max(1, s * RADIUS / 1000));
        if (s < 8) {
            return; // too small for the horn: a plain tile
        }
        g.setColor(GOLD);
        int segs = parts < SEGS ? parts : SEGS;
        for (int i = 0; i < segs; i++) {
            int lax = px(HORN_L[2 * i], x0, s), lay = px(HORN_L[2 * i + 1], y0, s);
            int rax = px(HORN_R[2 * i], x0, s), ray = px(HORN_R[2 * i + 1], y0, s);
            int lbx = px(HORN_L[2 * i + 2], x0, s), lby = px(HORN_L[2 * i + 3], y0, s);
            int rbx = px(HORN_R[2 * i + 2], x0, s), rby = px(HORN_R[2 * i + 3], y0, s);
            g.fillTriangle(lax, lay, rax, ray, lbx, lby);
            g.fillTriangle(rax, ray, rbx, rby, lbx, lby);
        }
    }

    private static int px(int v, int origin, int s) {
        return origin + (v * s + 500) / 1000;
    }

    /**
     * A filled rounded rectangle from rectangles and corner discs: fillRoundRect's
     * arcs differ between phones (and the emulator draws them nearly square).
     */
    private static void roundRect(Graphics g, int x, int y, int w, int h, int r) {
        r = Math.min(r, Math.min(w, h) / 2);
        g.fillRect(x + r, y, w - 2 * r, h);
        g.fillRect(x, y + r, w, h - 2 * r);
        int d = 2 * r;
        g.fillArc(x, y, d, d, 0, 360);
        g.fillArc(x + w - d - 1, y, d, d, 0, 360);
        g.fillArc(x, y + h - d - 1, d, d, 0, 360);
        g.fillArc(x + w - d - 1, y + h - d - 1, d, d, 0, 360);
    }
}
