# iDriveDeck add-ons plan (v1.0.1.5): Hello BMW + Restart iDrive hỏi trước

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
