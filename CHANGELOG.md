# Changelog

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
