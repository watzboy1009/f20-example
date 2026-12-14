# Changelog

## v1.0.1.5 (2026-12-14, chưa thử trên xe)
- **iDriveDeck add-ons** (bộ cài bước 2, không cần QNX): tick **Hello BMW** và/hoặc **Restart iDrive asks first**, bấm Apply. Restart: nút Restart iDrive sẵn có của iDrive Appearance giờ mở trang "Restart iDrive?" (Cancel / Restart now); chỉ Restart now gửi lệnh khởi động lại (raAction 47 của iDriveDeck). Apply luôn dựng từ file gốc; bỏ hết tick = trả gốc. Backup `F20-addons-<giờ>`; nhận cả backup `F20-hello-` của v1.0.1.4. Kế hoạch: `source/docs/iDriveDeck add-ons plan.md`.
- **Bỏ Restart iDrive và Hello BMW khỏi plugin F20 Tools** (tile, trang 102, action 32/41/43, model 54, worker `f20-restart-qnx`, 24 test restart, layout L5–L11, simulator restart). Trang F20 Tools còn: nền, version, ô Car picture (placeholder), effects (tắt). Mã cũ: tag v1.0.1.3.
- Bộ cài không còn bước kiểm tra / cài / gỡ plugin F20 Tools (payload, variants, `features.json`, `stage-payload.py`). Bước mới: 1 Kết nối, 2 iDriveDeck add-ons, 3 Car picture finder, 4 CarPlay checker. 29 test bộ cài (19 test add-on).

## v1.0.1.4 (2026-12-14, chưa thử trên xe)
- **Hello BMW chạy nhờ iDriveDeck, không cần QNX**: bộ cài bước 6 thêm nút Hello BMW vào My Vehicle > iDrive Appearance (app iDriveDeck đã có trên xe). Chỉ đổi `DeckAppearance.xml` và `DeckAppearance_ALL_Images.zip`; ID đổi sang 141/143/140 để không trùng app chủ. Backup 2 file gốc trên máy tính và trên xe; Remove trả đúng từng byte. Kế hoạch: `source/docs/Hello BMW via iDriveDeck plan.md`.
- Bộ cài: 15 test mới (43 test), `--simulate` có iDrive Appearance; `make_hello_host.py` vẽ ảnh 700 px và ảnh mô phỏng trang.

## v1.0.1.3 (2026-12-14, chưa thử trên xe)
- Bộ cài: **CarPlay checker** (chỉ đọc, ô tick riêng ở bước 5): phiên bản firmware, file cài đặt CarPlay (`/var/opt/conn/carplay/carplay.ini`), tiến trình CarPlay / Wi-Fi / Bluetooth đang chạy, tên các giao diện mạng, tên file FSC (không đọc nội dung), CarPlay Advanced / Wired CarPlay có cài không. Lưu báo cáo .txt trong Downloads. Không ghi gì lên xe. Bộ cài: 28 test.

## v1.0.1.2 (2026-12-14, chưa thử trên xe)
- Bộ cài: **Car picture finder** (chỉ đọc, có ô tick riêng): quét thư mục giao diện BMW trên xe, lưu danh sách file và các ảnh có tên liên quan tới xe vào zip trong Downloads, để tìm file hình xe của My Vehicle (bước 1 của `source/docs/Car picture plan.md`). Không ghi gì lên xe. 24 test bộ cài.

## v1.0.1.1 (2026-12-14, chưa thử trên xe)
- Bộ cài: tick chọn cài **Restart iDrive** và/hoặc **Hello BMW**, chỉ mục được chọn mới được cài; bỏ tick rồi cài lại để gỡ riêng một mục; nút **Gỡ toàn bộ** để gỡ F20 Tools khỏi xe. Bộ cài ghi `features.json` để biết xe đang có mục nào.
- Bộ cài dùng tiếng Anh. Thêm chế độ `--simulate` (xe giả trong bộ nhớ) và `Try-without-car.bat` để bấm thử trên máy tính không cần xe.
- Trang mỗi lựa chọn được tạo sẵn (`make_f20tools.py --variants`); test giao diện L11 cho cả 3 lựa chọn. Bộ cài: 19 test.
- Bản phát hành hiện tại là bản thử giao diện (UI-TEST): chưa có plugin cho xe (cần QNX SDP 6.5).

## v1.0.1 (2026-12-13, chưa thử trên xe)
- Hello BMW: ô mới mở trang 102 toàn màn hình với chữ "Hello BMW" và nút Close quay về trang F20 Tools. Chỉ XML + ảnh, không đổi code plugin.
- Bỏ chữ "CAR" trên trang F20 Tools.
- Số phiên bản hiện ở góc phải trên trang F20 Tools. Một nguồn duy nhất: file `VERSION` ở thư mục gốc.
- Test giao diện `tests/check_layout.py` (L1–L10); đã bắt và sửa lỗi trùng model 81.
- Thêm test H7, E16, E17 (24 case Restart + Hello). Simulator có trang Hello BMW (lệnh `h`, `c`).

## v0.1 (đang làm, chưa thử trên xe)
- Mục F20 Tools trong My Vehicle, nền xanh sao.
- Restart iDrive: lần bấm đầu hiện "Press again to restart", bấm lần nữa trong 5 giây thì khởi động lại; quá 5 giây thì huỷ.
- Mã hiệu ứng Snow / Rain / Meteor shower có sẵn nhưng tắt (bật bằng `build.sh --effects`).
- Rời trang hoặc iDrive đóng plugin khi đang hỏi thì huỷ câu hỏi.
- 21 test case Restart iDrive (6 happy, 15 edge) trong `source/native/tests/RESTART-TEST-CASES.md`, đều đạt.
- Simulator chạy trên máy tính: `source/native/simulator/`.
