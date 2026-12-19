# My Vehicle picture preview: test cases (v1.0.1.10)

Installer step 6, UI only: the page loads a `nbt-hero.png` from this computer, draws it on a simulated
My Vehicle tile and the installer checks the PNG and measures the car (`F20-release/preview.go`).
Nothing is sent to the car. Tests: `F20-release/preview_test.go`, run with `go test ./...` in `F20-release`.

| Id | Type | Steps | Expected |
|----|------|-------|----------|
| P1 | Happy | Clean 378x243 RGBA PNG, car box x 24..352, y 58..222 | OK, no problem, no warning; chunks IHDR IDAT IEND; car 329x165 = 87% of frame, 87.5% of factory car; gaps top 58, bottom 20, left 24, right 25; centre -0.5; 69 px to "18.2 km/h"; 20 px under the car body |
| P2 | Happy | `picture-preview` with no head IP, password or fingerprint; then the same with `--simulate` | Answers in both modes; the simulated car's files are unchanged (no car work) |
| P3 | Happy | Solid body to y 199, soft shadow (alpha 60) to y 209 | Bottom 209 (shadow counts for the gap), solid_bottom 199, gap under 33, gap under the body 43 |
| N1 | Negative | File that is not a PNG | Problem "not a PNG file" |
| N2 | Negative | Empty request, or text that is not base64 | Error "no picture received" |
| N3 | Negative | 400x243 picture | Problem "size is 400x243, My Vehicle needs 378x243" |
| N4 | Negative | Opaque RGB picture | Problem "needs RGBA 8-bit" + warning "no transparent pixels" |
| N5 | Negative | Fully transparent 378x243 | Problem "the picture is empty" |
| N6 | Negative | PNG cut in half | Problem "cut short" |
| N7 | Negative | Clean picture with an extra `caBX` chunk (as in the night photo) | Still usable (OK) but warning "extra PNG data [caBX] ... save it again as a clean PNG" |
| N8 | Negative | Palette PNG | Problem "colour is palette ..." |
| N9 | Negative | 16-bit RGBA PNG | Problem "RGBA 16-bit" |
| E1 | Edge | Car touches the bottom edge, or the left edge | Warning "touches the edge of the frame" |
| E2 | Edge | Car top at y 29 (40 px to the text line) / y 28 (39 px) | 40 px: no warning; 39 px: warning "only 39 px under the 18.2 km/h line" |
| E3 | Edge | Car centre +20 px / +20.5 px from the frame centre | +20: no warning; +20.5: warning "20.5 px right of centre" |
| E4 | Edge | Pixels with alpha 9 and alpha 8 | Alpha 9 counts as car, alpha 8 does not |
| E5 | Edge | 4 bytes after IEND | Listed as "+4 bytes after IEND" |
| E6 | Edge | Request cap; a 1x1 PNG | Cap holds a 3 MB picture; 1x1 is measured but refused for size |

Layout numbers (from Tobi's screen photo, approximate): tile body 378x364 under the red title, picture at its
bottom (top at y 121), "18.2 km/h" line ends at y 110. Factory car: 376x189 in the 378x243 frame.
