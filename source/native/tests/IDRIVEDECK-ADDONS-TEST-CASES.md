# iDriveDeck add-ons (Hello BMW + Restart iDrive hỏi trước): test cases (v1.0.1.5)

`cd F20-release && go test ./...` (file `addons_test.go`). Host files = iDriveDeck 0.7.20 `DeckAppearance` (`simhost/`).
Bản v1.0.1.4 (I1–I15, chỉ Hello BMW) được thay bằng các case dưới đây.

| # | Test | Loại | Kiểm tra |
| --- | --- | --- | --- |
| A1 | TestAddonsCheckReadyAndReadOnly | happy | Check báo sẵn sàng, không add-on nào bị chặn, không ghi gì, không chạy lệnh |
| A2 | TestApplyHelloOnly | happy | Chỉ 2 file app chủ đổi; cắt phần thêm = file gốc; zip = ảnh gốc + 59101/59120; backup xe + máy tính = gốc; bản ghi có `"hello"`; không comment XML |
| A3 | TestApplyRestartOnly | happy | Zip không đổi byte nào; nút 450 trỏ sang trang 141; trang "Restart iDrive?" có Cancel trước Restart now; chỉ nút Restart now gửi raAction 47 |
| A4 | TestApplyBothAnyOrderSameBytes | happy | Tick theo thứ tự nào cũng ra cùng 1 file |
| A5 | TestApplyTransitionsAlwaysFromOriginal | edge | 8 lần đổi tick liên tiếp: mỗi lần = bản dựng mới từ gốc; bỏ hết = gốc đúng từng byte; mọi backup đều là gốc |
| A6 | TestApplyNothingToChange | edge | Apply lại đúng trạng thái đang có: không đổi gì |
| A7 | TestMigrateFromHello1014 | edge | Xe có Hello từ v1.0.1.4 (backup F20-hello-): nhận ra, thêm Restart, trả gốc; giữ backup cũ |
| A8 | TestOriginalWithoutBackupCutsOut | edge | Mất bản ghi backup: cắt chính xác phần thêm, XML + ảnh = gốc |
| A9 | TestTamperedBackupIsNotUsed | negative | Backup hỏng: không dùng |
| A10 | TestEditedPartsRefused (2 case) | negative | Phần add-on bị sửa (Close, Restart now) và không có backup: từ chối, không đổi gì |
| A11 | TestAddonsRefusals (6 case) | negative | Không có app chủ, manifest thiếu zip ảnh, XML hỏng, zip hỏng, khoá mới, khoá v1.0.1.4: từ chối mọi Apply, không ghi backup |
| A12 | TestBlockedAddonOnly (6 case) | negative | Ô 360/241 bị chiếm, action 141 bị chiếm, ảnh 59101 đã có → chỉ chặn Hello; trang 141 bị chiếm, nút Restart khác, thiếu raAction 47 → chỉ chặn Restart; add-on còn lại vẫn cài được |
| A13 | TestBadChoicesChangeNothing | negative | Tên lạ, trùng tên: từ chối |
| A14 | TestAddonIdsAvoidHostHandlers | edge | Action 141/143/145/146 không trùng handler accent/snow/restart của app chủ |
| A15 | TestCorruptUploadChangesNothing | edge | Upload lỗi 1 byte: dừng trước khi đổi file thật |
| A16 | TestSwapFailurePutsFilesBack | edge | Lỗi khi đổi XML hoặc zip: file đang chạy được trả về |
| A17 | TestWithoutAccentModel | edge | Không có model 65300: không thêm vạch accent; trả gốc đúng |
| A18 | TestMergeNeedsLinePerTag | negative | XML 1 dòng: từ chối, không ghép bừa |
| A19 | TestAddonsThroughInstaller | happy | Qua bộ cài (--simulate): cần xác nhận fingerprint; check, apply cả 2, bỏ hết = gốc |
| A20 | TestApplyF20PageWithAll | happy | Tick cả 3: trang 100 có nút F20 Tools (không còn nút Hello), trang 142 có Hello, Restart (145), Snow (20), Rain (26), Car picture, Back, trạng thái; Close/Cancel về 142; zip thêm 59101/59102/59120; cắt ra = gốc |
| A21 | TestApplyF20PageAlone | happy | Chỉ trang F20: không có ô Hello/Restart, nút Restart của app chủ giữ nguyên, zip chỉ thêm 59102; bỏ tick = gốc |
| A22 | TestF20TransitionsAlwaysFromOriginal | edge | 7 lần đổi tick (từ trạng thái v1.0.1.5, thêm/bỏ trang F20): mỗi lần = bản dựng mới; cắt ra = gốc; bỏ hết = gốc |
| A23 | TestF20PageBlockedOnly | negative | Thiếu raAction 20: chỉ khoá trang F20, Hello + Restart vẫn cài được |
| A24 | TestF20WithoutAccentModel | edge | Không có model 65300: không thêm vạch 65306; cắt ra = gốc |
| A25 | TestRestartNoLongerChecked | edge | v1.0.1.7: host không hợp Restart (trang 141 bị chiếm, nút 450 đổi, thiếu raAction 47) không còn khoá gì; Hello vẫn cài |
| A26 | TestLegacyRestartIsCleanedOnApply | happy | Xe có Restart asks first (cài bằng bản cũ): Check ghi chú; Apply với {} / Hello / F20+Hello / F20 cho đúng bản dựng mới, nút Restart gốc trở lại |

Từ v1.0.1.7 các test dùng "restart" (A1–A24) dựng xe "bản cũ" qua `oldList` + `applyList`; chọn "restart" qua bộ cài bị từ chối (A13, A19).

Plugin F20 Tools (`source/native`, `make -f host-test.mk test`): test-v01 / test-full (effects, Car picture, action 32 cũ
không còn xử lý) + `check_layout.py` L1–L4, L10, L12 (không còn id nào của Restart / Hello BMW).
