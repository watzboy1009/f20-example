# Hello BMW via iDriveDeck plan (v1.0.1.4)

> **v1.0.1.5:** Hello BMW giờ là 1 trong 2 add-on của bước 2 "iDriveDeck add-ons" (cùng Restart iDrive hỏi trước).
> Phần XML/ảnh của Hello không đổi. Install/Remove được thay bằng Apply (tick/bỏ tick), backup đổi tên thành
> `F20-addons-<giờ>/` + `f20-addons.json` (backup `F20-hello-` cũ vẫn được nhận). Xem `iDriveDeck add-ons plan.md`.

Hello BMW chạy trên xe **không cần QNX SDP 6.5**: thay vì plugin F20 Tools riêng, bộ cài ghép trang Hello BMW
vào app **iDrive Appearance** của iDriveDeck đã cài trên xe (thư mục `Plugins/DeckAppearance`, connector 243).
Tobi duyệt phương án này ngày 2026-12-14. Đề xuất đầy đủ (bằng chứng, rủi ro): doc "Đề xuất: Hello BMW chạy nhờ iDriveDeck".

## Vì sao làm được
- Manifest của iDriveDeck trỏ `<DescFile>` và `<ImageDBFile>` tới file XML và zip ảnh trong thư mục plugin;
  framework BMW đọc 2 file này. File `.so` chỉ xử lý các `raAction` nó đăng ký (`addHandler`).
- Trang Hello chỉ dùng `hmiAction` (chuyển trang), không cần code.
- iDriveDeck đã làm y như vậy với trang Exhaust Flap (`source/tools/merge_exhaust_flap_page.py`).

## Thay đổi trên xe
Chỉ 2 file: `DeckAppearance.xml` và `DeckAppearance_ALL_Images.zip`. Không đụng `.so`, manifest, worker.

| Phần | Giá trị | Ghi chú |
| --- | --- | --- |
| Nút trên trang 100 | `button 451` "Hello BMW", x 360 y 241, 320x54 | ô trống cạnh Restart iDrive |
| Mở trang | `hmiAction 141 → 140` | 41 của F20 trùng nút accent của app chủ |
| Trang mới | `hmiState 140 "Hello BMW"` | 102 trùng trang "iDriveDeck UI" |
| Nút Close | `button 520`, `hmiAction 143 → 100`, 240,330, 220x56 | |
| Ảnh | model 200 → 59101 (nền sao 700x440), 201 → 59120 (chữ 700x160) | vẽ bằng `source/tools/make_hello_host.py` |
| Vạch accent | `image 65304`, model 65300 | chỉ khi app chủ có model 65300 |

- Không dùng comment XML làm dấu: không file XML nào của iDriveDeck có comment, chưa biết parser của xe có chịu không.
  Bộ cài nhận ra Hello BMW bằng dòng `<button id="451" action="141" text="Hello BMW">`.
- Mọi nội dung gốc giữ nguyên từng byte; cắt đúng phần đã thêm ra là được file gốc (bộ cài tự kiểm tra trước khi ghi).
- Trước khi ghi, bộ cài đọc XML thật trên xe và từ chối nếu: không có app chủ, manifest không có zip ảnh, bất kỳ ID nào
  đã bị dùng, ô 360/241 đã có nút, XML/zip hỏng, hoặc còn khoá của lần trước.

## Backup và gỡ
1. Lưu 2 file gốc trên máy tính: `Downloads/F20Tools-backups/<thời gian>/DeckAppearance/`.
2. Lưu 2 file gốc trên xe: `/var/opt/hmi/data/ID5/PluginBackups/F20-hello-<thời gian>/` + `f20-hello.json` (hash gốc, hash mới).
3. Upload file mới vào thư mục tạm, đọc lại so byte, đổi chỗ với file thật, đọc lại lần nữa. Lỗi ở đâu thì trả file gốc về.
4. **Remove Hello BMW**: tìm backup khớp hash file đang chạy, trả đúng 2 file gốc. Không có backup khớp thì cắt phần đã thêm
   (nếu phần đó bị sửa thì từ chối, dùng ID6Apps Installer cài lại iDrive Appearance).
5. Cài lại / cập nhật iDriveDeck sẽ thay cả thư mục app chủ: Hello BMW mất, chạy lại bước 6 của bộ cài.

## Các bước
1. ✓ Code: `F20-release/hostpage.go`, bước 6 trong `index.html`, ảnh `F20-release/hostpage/` (`make_hello_host.py`).
2. ✓ Test: `F20-release/hello_test.go` (danh sách: `source/native/tests/HELLO-IDRIVEDECK-TEST-CASES.md`).
3. ✓ Simulate: `--simulate` có iDrive Appearance (file gói iDriveDeck 0.7.20 trong `F20-release/simhost/`);
   `make_hello_host.py --preview` vẽ trang 100 và trang Hello từ file đã ghép.
4. ✓ Run: ảnh mô phỏng v1.0.1.4 đã xóa khỏi repo (giao diện Install/Remove đã thay bằng Apply).
5. ✓ Tobi duyệt kết quả, đóng gói 1.0.1.4.
6. ○ Thử trên xe (chỉ khi Tobi đồng ý, xe đỗ, P): Check → Install → giữ núm volume → My Vehicle > iDrive Appearance >
   Hello BMW → Close → Back → Remove → khởi động lại → menu như cũ.

## Còn phải xác nhận trên xe
- Xe có iDrive Appearance và file giống gói 0.7.20 (Check sẽ báo).
- Framework chấp nhận trang 140 và ảnh 59xxx trong app chủ.
- Close (`hmiAction → 100`) có quay lại như Back hay thêm một trang vào lịch sử.
