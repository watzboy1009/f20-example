# Hello BMW – test case giao diện

Chạy: `make -f host-test.mk layout` (trang đầy đủ + 3 lựa chọn của bộ cài) (cũng nằm trong `make -f host-test.mk test`).
Script: `tests/check_layout.py`, đọc `manifests/F20Tools.xml` và `F20Tools_ALL_Images.zip`.

| Mã | Loại | Kiểm tra |
|----|------|----------|
| L1 | edge | ID action, model, component không trùng nhau |
| L2 | edge | Mọi nút/ảnh trỏ tới action, model, trang có thật |
| L3 | edge | Mọi ảnh dùng trên trang đều có trong file zip ảnh |
| L4 | edge | Mọi thành phần nằm gọn trong màn hình 1280x480 |
| L5 | happy | Trang chính có đúng 1 nút "Hello BMW", bấm vào mở trang 102 |
| L6 | happy | Trang 102 tên "Hello BMW", có nền toàn màn hình và ảnh chữ "Hello BMW" (59120) |
| L7 | happy | Trang 102 chỉ có 1 nút "Close", bấm vào quay về trang 100 |
| L8 | edge | Trang 102 không gửi lệnh gì xuống plugin (không thể đụng tới xe) |
| L9 | edge | Nút Close nằm dưới chữ, không đè lên, đủ lớn để bấm (≥160x48) |
| L10 | happy | `f20_version.h` khớp file `VERSION`; chữ phiên bản được vẽ ở góc phải trên trang chính |
| L11 | happy/edge | Mỗi lựa chọn của bộ cài (restart, hello, restart+hello) chỉ có đúng ô đã chọn; model 54 luôn có; không có Hello thì không có trang 102 và ảnh Hello |

Test hành vi plugin (trong `test_restart_cases.cpp`, xem RESTART-TEST-CASES.md):

| Mã | Loại | Kiểm tra |
|----|------|----------|
| H7 | happy | Mở Hello BMW rồi Close: trang F20 Tools vẫn "asks first", không chạy gì |
| E16 | edge | Restart đang hỏi mà mở Hello BMW thì câu hỏi bị huỷ; bấm Restart sau khi Close chỉ hỏi lại |
| E17 | edge | Nếu action 41/43 lỡ gửi xuống plugin thì không có gì xảy ra |

Ghi chú: test L1 đã bắt được lỗi thật lúc làm: model 81 bị dùng 2 lần (ô trống và chữ Hello). Đã đổi sang model 200/201.

Khi rời trang 100 sang trang 102, plugin coi như trang 100 bị ẩn và huỷ câu hỏi Restart đang chờ
(đã có test E-case trong `RESTART-TEST-CASES.md`).
