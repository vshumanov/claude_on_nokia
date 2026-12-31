package io.github.emir.claudes40;

import java.util.Timer;
import java.util.TimerTask;

import javax.microedition.lcdui.Canvas;
import javax.microedition.lcdui.Font;
import javax.microedition.lcdui.Graphics;

/**
 * Start-up screen: the gold Gjallarhorn (Logo) above the "Heimdall" wordmark in
 * the device font, a hairline filling underneath while the jingle plays once.
 * About 3 s; any key skips. Full screen, all sizes derived from
 * getWidth()/getHeight().
 */
final class Splash extends Canvas {

    private static final int FRAME_MS = 60;
    private static final int FRAMES = 50;

    private final ClaudeS40MIDlet midlet;
    private Timer timer;
    private int frame;
    private boolean done;

    Splash(ClaudeS40MIDlet midlet) {
        this.midlet = midlet;
        setFullScreenMode(true);
    }

    protected void showNotify() {
        if (timer != null || done) {
            return;
        }
        Sound.play(midlet.settings, Sound.JINGLE);
        timer = new Timer();
        timer.schedule(new TimerTask() {
            public void run() {
                tick();
            }
        }, FRAME_MS, FRAME_MS);
    }

    protected void hideNotify() {
        stop();
    }

    private synchronized void tick() {
        frame++;
        if (frame >= FRAMES) {
            finish();
        } else {
            repaint();
        }
    }

    private void stop() {
        if (timer != null) {
            timer.cancel();
            timer = null;
        }
    }

    private synchronized void finish() {
        if (done) {
            return;
        }
        done = true;
        stop();
        midlet.afterSplash();
        repaint(); // the spinner, while the backup is still being read
    }

    protected void keyPressed(int keyCode) {
        finish();
    }

    /** For the emulator harness and tests: freeze on a given frame. */
    synchronized void setFrame(int f) {
        frame = f;
        repaint();
    }

    protected synchronized void paint(Graphics g) {
        int w = getWidth();
        int h = getHeight();
        g.setColor(Theme.bg);
        g.fillRect(0, 0, w, h);

        int size = Math.min(w * 46 / 100, h * 44 / 100); // horn tile width
        int cy = h * 2 / 5;
        Logo.draw(g, w / 2, cy, size, 100, Logo.ALL);

        int gap = Math.max(8, size / 8);
        int ty = cy + size / 2 + gap;
        g.setColor(Theme.ink);
        Font f = Font.getFont(Font.FACE_PROPORTIONAL, Font.STYLE_BOLD, Font.SIZE_LARGE);
        g.setFont(f);
        g.drawString("Heimdall", w / 2, ty, Graphics.TOP | Graphics.HCENTER);

        int ly = ty + f.getHeight() + Math.max(10, size / 8);
        int lw = size * 3 / 4;
        int lx = (w - lw) / 2;
        g.setColor(Theme.border);
        g.fillRect(lx, ly, lw, 2);
        g.setColor(Theme.accent);
        g.fillRect(lx, ly, lw * Math.min(frame, FRAMES) / FRAMES, 2);

        if (done && midlet.restoringSetup()) {
            // the intro is over but the setup backup is still being read (a permission prompt, a slow card)
            int sz = Math.max(16, w / 12);
            Busy.spinner(g, (w - sz) / 2, ly + 14, sz);
            Busy.on(this);
        } else {
            Busy.off(this);
        }
    }
}
