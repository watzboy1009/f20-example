# Hello BMW plan (v1.0.1)

Tính năng đơn giản: bấm ô **Hello BMW** trên trang F20 Tools thì mở một trang riêng toàn màn hình
hiện chữ "Hello BMW", có nút **Close** để quay lại trang trước. (Tobi chọn phương án 1: trang riêng.)

## Thiết kế

| Phần | Giá trị |
|------|---------|
| Ô trên trang chính (100) | nút "Hello BMW", dòng phụ "show message" |
| Hành động mở | `hmiAction 41 → trang 102` |
| Trang mới | `hmiState 102 "Hello BMW"` |
| Nền | ảnh 59101 (bầu trời sao, không chữ), toàn vùng 1160x428 |
| Chữ | ảnh 59120 ("Hello BMW" cỡ 110 px), vẽ sẵn thành ảnh để chữ luôn đẹp |
| Nút Close | `button 520`, `hmiAction 43 → trang 100`, 220x56, giữa màn hình phía dưới chữ |
| Model | 200 (nền), 201 (chữ) |

- Không cần sửa code C++ của plugin: mọi thứ nằm trong XML + ảnh. Trang Hello không gửi lệnh gì xuống
  plugin nên không thể đụng tới xe.
- Khi mở trang 102, trang 100 bị ẩn, plugin tự huỷ câu hỏi Restart đang chờ (nếu có).
- Bản v0.1: ô Hello BMW nằm cạnh Restart iDrive. Bản có hiệu ứng: ô thứ 3 ở hàng CAR.

## Các bước

1. ✓ Sửa `source/tools/make_f20tools.py`: thêm ô, trang 102, ảnh 59101/59120, ảnh preview `*-hello.png`.
2. ✓ Sinh lại `native/manifests/F20Tools.xml` và `F20Tools_ALL_Images.zip`:
   `cd source && python3 tools/make_f20tools.py --preview ../images/f20tools-v0.1-preview.png`
3. ✓ Số phiên bản: file `VERSION` (1.0.1) ở thư mục gốc; generator vẽ "v1.0.1" ở góc phải trên và sinh
   `native/src/common/f20_version.h` (simulator dùng). Đổi phiên bản: sửa `VERSION`, chạy lại generator.
4. ✓ Test: `make -f host-test.mk test` (layout L1–L10 + H7, E16, E17; xem `native/tests/HELLO-BMW-TEST-CASES.md`).
5. ✓ Simulator: lệnh `h` (mở Hello) / `c` (Close), demo có thêm phần Hello BMW.
6. ○ Build QNX (`build.sh`) và đóng gói bằng F20-release (`stage-payload.py --version 1.0.1`) khi có QNX SDP 6.5.
7. ○ Thử trên xe (chỉ khi Tobi đồng ý):
   - ô Hello BMW hiện đúng, bấm vào mở trang chữ to;
   - nút Close quay lại trang F20 Tools;
   - nút Back trên núm iDrive cũng quay lại;
   - **cần xác nhận**: Close dùng `hmiAction → 100` có thể thêm một trang mới vào lịch sử thay vì "lùi lại".
     Nếu sau Close bấm Back mà lại vào Hello BMW, sẽ đổi Close sang cách quay lại khác.
