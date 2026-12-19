# Background reader (v1.0.1.11): bản đồ hiện trạng và kế hoạch

Rủi ro: **Xanh (chỉ đọc)**. Không ghi gì lên xe.

## 1. Bản đồ hiện trạng (từ bản scan 2026-12-14, chưa đọc kích thước)
- Nền iDrive 6 là một cảnh 3D, không phải một ảnh: `/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l/widgetasset/background/` (28 file).
  - `bitmaps/`: 7 PNG gồm tex_glow, tex_subline, tex_hl, tex_line, tex_sky, wi_texture2d1, wi_texture2d2 (tên có tiền tố hash).
  - `meshes/`: 7 file .rsvi. `shaders/`: 12 file .shd. Ngoài ra có `scene.pbx` (màu) và `widget.pbw`.
- Bản xe M (`bmwm/id6l/...`, 30 file) có thêm tex_sky1, glow1, hl1. Xe của Tobi là F20 118i nên dùng `bmw/id6l`, đọc thêm `bmwm` để so sánh.
- Cùng loại: `widgetasset/backgroundAZList` (10 file, nền danh bạ A-Z).
- Chưa biết: kích thước từng PNG, PNG nào là nền nhìn thấy (nghi là tex_sky), `resources.ptr` có lập chỉ mục các file này không.
- Cách đọc đã có: `pictureCar` / `ReadSystemFile` (`cat`) trong `picture.go`, đường dẫn phải khớp `checkReadOnlyPath`.
- Custom-ID6-Apps (MIT) đã sửa tại chỗ nhóm file widgetasset để đổi màu accent, nên về nguyên tắc sửa được. Phần tự khôi phục của nó chạy trên xe (QNX) nên F20 Tools không có.

## 2. Thiết kế
- Bước 7 trong bộ cài: **Background reader** (ô tick riêng, chỉ đọc, cần SSH, Tobi tự gõ mật khẩu).
- Đọc: `find` ba thư mục `bmw/id6l/widgetasset/background`, `bmwm/id6l/widgetasset/background`, `bmw/id6l/widgetasset/backgroundAZList`, rồi `cat` từng file (tối đa 5 MB mỗi file, 20 MB tổng).
- Lưu về PC: `Downloads\BMW\F20-car-files\background-<giờ>\`, giữ nguyên cây thư mục.
- `background-report.txt`: kích thước, sha256, độ rộng x cao của PNG và có alpha không, màu trong `scene.pbx`, so khớp `bmw` với `bmwm`.
- `background-preview.png`: ghép mọi PNG trên nền caro để nhìn ra ảnh nào là nền.
- Chỉ dùng lệnh: `uname`, `cat nbt_version.txt`, `test -d`, `find`, `cat`.
- Không đưa file BMW vào git (thêm `F20-car-files/` và `background-*` vào .gitignore).

## 3. Id mới
Không có id RHMI hay file mới trên xe.

## 4. Lớp an toàn màn hình đen
Không áp dụng (không ghi). Chỉ cần: đường dẫn nằm trong `/opt/hmi/ID5/data/ro`, không có `..`, không ghi.

## 5. Khôi phục
Không cần, vì xe không đổi gì. Xóa thư mục `background-<giờ>` trên PC là xong.

## 6. Test (Go, `background_test.go`)
- Happy: xe giả có đủ 28 + 30 + 10 file, lưu đủ, sha256 đúng, báo cáo đúng kích thước, ảnh xem trước được tạo.
- Negative: thư mục không tồn tại, một file đọc lỗi, file lớn hơn 5 MB bị bỏ qua và ghi lại, đường dẫn lạ (`..`, ngoài `ro`) bị từ chối, PNG hỏng không làm hỏng cả lần đọc.
- Edge: hai lần đọc trong cùng một giây (hậu tố -2), thư mục đích đã có, xe không có `bmwm`.
- Kiểm tra "không ghi": xe giả ghi lại mọi lệnh, chỉ có các lệnh trong danh sách trên.
- Simulator: `--simulate` thêm cảnh nền giả (PNG nhỏ sinh trong `simcar.go`).

## 7. Phiên bản
`VERSION` trên PC là 1.0.1.9. CHANGELOG đã có 1.0.1.10 (xem trước ảnh xe, chưa phát hành). Feature này là **1.0.1.11**.

## 8. Câu hỏi mở cho Tobi
1. Đọc cả `bmwm` và `backgroundAZList`, hay chỉ `bmw/id6l`? (Đề xuất: đọc cả ba, đều nhỏ.)
2. Lưu ở `Downloads\BMW\F20-car-files\` theo quy tắc mới: đồng ý không?
