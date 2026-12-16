# iDriveDeck add-ons plan (v1.0.1.5–v1.0.1.7): Hello BMW, trang F20 Tools (Restart iDrive hỏi trước: bỏ ở v1.0.1.7)

## v1.0.1.7: bỏ add-on Restart iDrive hỏi trước (Tobi, 2026-12-14)
- Lý do: iDrive Appearance đã có sẵn nút Restart iDrive.
- Bộ cài chỉ còn tick Hello BMW và F20 Tools page. Trang F20 không còn ô Restart.
- Add-on restart thành "legacy" (`addon.legacy` trong addons.go): không chọn được (sortKeys từ chối), không kiểm tra
  Blocked, nhưng vẫn nhận ra trên xe: Check ghi chú, Apply luôn dựng từ gốc nên cắt nó ra và trả nút 450 về action 47.

## v1.0.1.6: trang F20 Tools (Tobi duyệt cách A, 2026-12-14; đề xuất https://claude.ai/artifact/81EqoTEYsRsdQvkZsp9Lxa)

| Phần | Giá trị |
| --- | --- |
| Nút trang 100 | `button 452 "F20 Tools"`, x 360 y 241 (ô Hello cũ), `hmiAction 147 → 142` |
| Trang | `hmiState 142 "F20 Tools"`, nền `image 460` model 202 → ảnh 59102 (700x440, chữ F20 Tools + version, `make_hello_host.py`) |
| Hàng 1 (y 70) | Hello BMW `button 451` (nếu tick) · Restart iDrive `button 453 action 145` (nếu tick, mở trang hỏi) |
| Hàng 2 (y 137) | Snow `button 454 action 20` · Rain `button 455 action 26` (lệnh sẵn có của iDrive Appearance) |
| Hàng 3 (y 204) | `label 456` "Car picture: coming later" · Back `button 458`, `hmiAction 148 → 100` |
| Trạng thái | `label 457` model 50; vạch accent `image 65306` nếu có model 65300 |

- Có trang F20 thì Hello không còn ở trang 100; Close (143) và Cancel (146) quay về 142. Không có trang F20 thì như v1.0.1.5.
- Không đổi tên mục My Vehicle (A+ chưa làm). Meteor shower không có (iDriveDeck không có lệnh).
- Bộ cài ghép mọi add-on được tick thành 1 khối cho mỗi chỗ chèn, nên cắt ra đúng từng byte với mọi tổ hợp.

## v1.0.1.5

Tobi duyệt ngày 2026-12-14 (cách 1: dùng nút Restart iDrive sẵn có của iDrive Appearance, cho nó hỏi trước).
Đề xuất đầy đủ: https://claude.ai/artifact/SaWenXy8aVa8LmsPjn8Rjy. Hello BMW giữ nguyên cách làm của
`Hello BMW via iDriveDeck plan.md` (v1.0.1.4).

## Tóm tắt
- Cả hai tính năng nằm trong app **iDrive Appearance** của iDriveDeck (`Plugins/DeckAppearance`, connector 243).
  **Không cần QNX SDP 6.5**: chỉ sửa XML (+ 2 ảnh cho Hello BMW). Không đụng `.so`, manifest, worker.
- Plugin F20 Tools không còn Restart iDrive và Hello BMW. Bộ cài không còn bước cài plugin (bước 2–3 cũ).
  Mã cũ còn trong git tag v1.0.1.3.

## Restart iDrive (hỏi trước)
iDrive Appearance đã có nút `button 450 "Restart iDrive"` gửi `raAction 47` → `deck-accent-qnx --restart`
(sync() + sysmgr_reboot(), iDriveDeck accent_tool.c). Bấm là khởi động lại ngay. Add-on đổi thành:

| Phần | Giá trị |
| --- | --- |
| Nút 450 trên trang 100 | `action="47"` → `action="145"` (chỉ đổi đúng dòng này) |
| Mở trang hỏi | `hmiAction 145 → 141` |
| Trang mới | `hmiState 141 "Restart iDrive?"` |
| Chữ | `label 530` "Park first. iDrive will restart." |
| Cancel | `button 532`, `hmiAction 146 → 100`, đứng **trước** để núm xoay bắt đầu ở Cancel |
| Restart now | `button 531`, `raAction 47` (handler sẵn có của iDriveDeck) |
| Trạng thái | `label 533`, model 50 (iDriveDeck ghi kết quả/lỗi restart vào đây) |
| Vạch accent | `image 65305`, model 65300 (nếu app chủ có) |

Không có hẹn giờ 5 giây như bản cũ (cần code). Chỉ 1 nút trên xe gửi raAction 47: Restart now.

## Bộ cài: bước 2 "iDriveDeck add-ons"
- Ô tick: Hello BMW, Restart iDrive asks first. Nút **Check** (chỉ đọc) và **Apply** (cần tick "xe đã đỗ").
- Apply luôn dựng lại **từ file gốc**: backup khớp trên xe (`PluginBackups/F20-addons-<giờ>/`, hoặc `F20-hello-<giờ>/`
  của v1.0.1.4), nếu không có thì cắt chính xác phần add-on khỏi file đang chạy. Rồi thêm các add-on được tick.
  Bỏ hết tick + Apply = trả file gốc.
- Mỗi Apply có add-on: lưu gốc trên máy tính (`Downloads/F20Tools-backups/`) và trên xe, kèm `f20-addons.json`.
- Từng add-on không hợp với bản iDrive Appearance trên xe (ID bị chiếm, nút Restart khác, thiếu raAction 47...)
  chỉ bị khoá riêng ô tick đó.
- Upload tên tạm, đọc lại, đổi tên; lỗi giữa chừng trả file cũ.

## Bỏ khỏi F20 Tools
Plugin: tile Restart + xác nhận 2 lần, model 54, action 32, worker f20-restart-qnx, tile Hello + trang 102,
action 41/43, ảnh 59101/59120. Test: 24 case restart, layout L5–L11. Simulator restart_sim. Bộ cài: check/install/uninstall
plugin, payload/variants, features.json, stage-payload.py. Giữ: effects (tắt, `--effects`), trang F20 + version +
ô Car picture (placeholder), Car picture finder, CarPlay checker.

## Cần xác nhận trên xe (chưa thử)
- iDriveDeck + iDrive Appearance có trên xe; XML/zip trên xe giống bản 0.7.20 (bộ cài tự đọc và kiểm tra).
- Nút 450 mở trang hỏi; Cancel quay về; Restart now khởi động lại iDrive.
- Cài lại iDriveDeck sẽ xoá add-on: chạy lại bước 2.
