## TODO

### Performance & Memory
- [x] **Optimize animation memory usage:** Reduce the memory footprint for the pixelated and text flow animations (currently using ~20MB).
  - [x] **Android regression test:** Verify that sleep mode and app rehydration do not break ticker layouts or cause missing backgrounds and text flow after optimizing animation memory.
- [ ] **Fix Font Scaling:** Improve the font rendering to utilize fyne detected display dpi instead of fast approx calculation, might regress memory usage.

### Bug Fixes
- [x] **Fix Windows multi-monitor DPI scaling bug:** Investigate and resolve why dragging the standalone `.exe` window to a monitor with a different DPI causes a window/app width and height mismatch (resulting in a black background until the window is resized or toggled).
