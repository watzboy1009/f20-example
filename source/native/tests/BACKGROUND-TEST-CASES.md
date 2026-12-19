# Background reader: test cases (v1.0.1.11)

Installer step 7, read only: copies the iDrive background scene files from the car to `Downloads\BMW\F20-car-files\background-<time>\`
(`F20-release/background.go`). Tests: `F20-release/background_test.go`, run with `go test ./...` in `F20-release`.
The demo car (`addDemoBackground`) has 15 files: bmw 6, bmwm 7, A-Z list 2; 6 of them PNG.

| Id | Type | Steps | Expected |
|----|------|-------|----------|
| B-H1 | Happy | Read the demo car | 15 files, 6 PNG, 0 skipped; same folder layout and bytes as on the car; folder `F20-car-files/background-...` |
| B-H2 | Happy | Same read, compare the car before/after and list the commands | Car unchanged; only uname, cat nbt_version, test -d, find -type f, cat |
| B-H3 | Happy | Read the report | sizes and sha256; "256x128 RGBA (has alpha)"; colour names of scene.pbx; bmw/bmwm comparison (same / different / only in bmwm) |
| B-H4 | Happy | Open background-preview.png | Valid PNG, 4 columns x 2 rows of 256 px cells (6 PNG) |
| B-N1 | Negative | Car without the BMW interface folder | Error "not found" |
| B-N2 | Negative | Car with the interface folder but no background folders | Error "none of the background folders", no folder made on the PC |
| B-N3 | Negative | Car without bmwm | Reads the other 8 files; report says bmwm is not there |
| B-N4 | Negative | A file over 5 MB | Skipped and counted, others saved, not on disk |
| B-N5 | Negative | File names with a space or a quote | Never read (no command runs for them), counted as skipped |
| B-N6 | Negative | A "PNG" that does not decode | Saved, report says "cannot decode", read goes on |
| B-N7 | Negative | One file fails to read | Skipped, "read failed: I/O error" in the report, 14 files saved |
| B-N8 | Negative | More than 20 MB in total | Files past the limit skipped; total stays under limit + one file |
| B-N9 | Negative | SSH answers nothing (first command fails) | Error "could not run commands on the head unit" |
| B-E1 | Edge | Two reads in the same second | Second folder ends in -2; first untouched |
| B-E2 | Edge | F20-car-files does not exist yet / holds older files | Created / older files untouched |
| B-E3 | Edge | No PNG on the car | Read works, no contact sheet, report says "(no PNG)" |
| B-E4 | Edge | A 1024x512 PNG | Scaled into its cell; sheet keeps its size |
| B-E5 | Edge | Look at everything saved | All inside the new folder (files + report + preview); simulated read has "SIMULATED-" in the folder name |
