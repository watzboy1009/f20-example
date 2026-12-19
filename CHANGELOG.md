# Changelog

## v1.0.1.11 (2026-12-19, chưa phát hành)
- Bộ cài: **Background reader** (chỉ đọc, bước 7, ô tick riêng, cần SSH): sao chép các file vẽ nền iDrive 6 về PC. Nền là cảnh 3D (sky, floor, glow, line, mesh, shader), không phải một ảnh. Đọc `bmw/id6l/widgetasset/background`, `bmwm/id6l/widgetasset/background` và `bmw/id6l/widgetasset/backgroundAZList` bằng `find` + `cat` (tối đa 5 MB mỗi file, 20 MB tổng). Lưu vào `Downloads\BMW\F20-car-files\background-<giờ>\` (giữ nguyên cây thư mục) cùng `background-report.txt` (kích thước, sha256, kích thước PNG, tên màu trong scene.pbx, so khớp bmw với bmwm) và `background-preview.png` (ghép mọi PNG trên nền caro).
- Thao tác mới `background-read` (`background.go`). Không ghi, không đổi gì trên xe. `--simulate` có cảnh nền giả. 16 test mới (B-H1..4, B-N1..9, B-E1..5), bộ cài 69 test. Kế hoạch: `source/docs/Background reader plan.md`.

## v1.0.1.10 (2026-12-17, chưa phát hành)
- Bộ cài: **My Vehicle picture preview** (bước 6, ô tick riêng, chỉ giao diện, không cần xe, không gửi gì lên xe): chọn `nbt-hero.png` tự làm, xem trên ô My Vehicle giả lập (nền xám lấy từ ảnh chụp màn hình của Tobi, tiêu đề đỏ, 2 dòng số liệu). Kiểm tra PNG (378x243, RGBA 8-bit, chỉ IHDR/IDAT/IEND như ảnh gốc) và đo: xe rộng bao nhiêu % khung / % xe gốc, khoảng trống dưới thân xe, bóng xuống tới đâu, trên / trái / phải, lệch tâm, khoảng cách tới dòng "18.2 km/h". Có đường kẻ, zoom 1-3x, so sánh với ảnh thứ hai (ví dụ ảnh gốc BMW).
- Thao tác mới `picture-preview` (`preview.go`), giới hạn yêu cầu 4 MB để nhận ảnh. 18 test mới (P1-P3, N1-N9, E1-E6), bộ cài 53 test.

## v1.0.1.9 (2026-12-16, chưa thử trên xe)
- Đổi tên bước 5 **Coding reader** → **Headunit reader** (Tobi). Báo cáo mới: `F20Tools-headunit-reader-<địa chỉ>-<giờ>.txt` (+ .json để so lần sau), `F20Tools-headunit-reader-modules-<giờ>.txt`. Kế hoạch: `source/docs/Headunit reader plan.md`. Chức năng giữ nguyên.
- Sửa: hai lần đọc trong cùng một giây không còn ghi đè báo cáo của nhau (thêm hậu tố -2, -3); "so với lần trước" chọn đúng lần đọc mới nhất. 48 test bộ cài.

## v1.0.1.8 (2026-12-15, chưa thử trên xe)
- Bộ cài: **Headunit reader** (chỉ đọc, bước 5, ô tick riêng, không cần SSH): nối HSFZ tới gateway cổng 6801 qua ENET. **Find modules** hỏi `22 F150` + `22 F101` ở mọi địa chỉ 00-7F, liệt kê module trả lời kèm tên CAFD. **Read coding** đọc `F101`, `37FE` (dấu coding) và mọi khối `3000-3FFF` của một module, hiện dạng hex thô. Lưu báo cáo .txt trong Downloads.
- Chỉ gửi UDS `22`: mọi lệnh khác (2E, 10, 27, 31, 14, 11, 2F...) bị chặn trước khi gửi. Gateway giả (`simgateway.go`) cho test và `--simulate`. Bộ cài: 48 test (thêm 12 test coding).
- Head unit (63): chỉ đọc `3000-3010` (coding NBT Evo + chữ ký, theo evocode) → vài giây thay vì vài phút. Giải mã SVK theo bố cục đã kiểm chứng trên xe thật (các mục 8 byte ở cuối).
- **Tên tham số**: khi có catalog cho đúng CAFD của module thì hiện tên + giá trị cạnh hex. Có sẵn catalog khởi đầu của evocode (Apache-2.0; CAFD 00001EF6 006.031.014: A4A, CarPlay full-screen, CarPlay enable). Thêm catalog `cafd_<id>.json` vào `Downloads/F20Tools-catalogs`. Các mục BimmerCode (âm lượng khởi động, chuông, start animation...) chưa có vị trí byte công khai.
- Khối HU có tên theo BimmerCode expert mode (3000 HMI, 3001 EXBOX, 3002 AUDIO_TUNER_TRAFFIC, 3003 TELEFON_TELEMATIK_ONLINE, 3004 SYSTEM_EINSTELLUNGEN, 3005 APIX_CID; 3010 = chữ ký).
- **So với lần đọc trước**: mỗi lần đọc lưu thêm .json; lần sau liệt kê từng byte đổi (khối, byte, cũ → mới, bit nào). Dùng để tìm vị trí một mục BimmerCode: đọc, đổi 1 mục, đọc lại.
- Find car điền cả IP gateway; nếu chỉ gateway trả lời (không thấy head unit) vẫn dùng được cho Headunit reader.

## v1.0.1.7 (2026-12-14, chưa thử trên xe)
- **Bỏ add-on "Restart iDrive asks first"** (Tobi: iDrive Appearance đã có sẵn nút Restart iDrive). Bước 2 của bộ cài chỉ còn tick **Hello BMW** và **F20 Tools page**; trang F20 Tools không còn ô Restart.
- Xe đã cài Restart asks first bằng v1.0.1.5/1.0.1.6: Check ghi chú "is on the car but removed in v1.0.1.7"; Apply (bất kỳ lựa chọn nào) cắt nó ra và trả lại nút Restart iDrive gốc của iDrive Appearance. Chọn "restart" bị từ chối, không đổi gì.
- Test bộ cài: 36 (thêm TestRestartNoLongerChecked, TestLegacyRestartIsCleanedOnApply).

## v1.0.1.6 (2026-12-14, chưa thử trên xe)
- **Trang F20 Tools trong iDrive Appearance** (add-on thứ 3, tick "F20 Tools page", không cần QNX): nút **F20 Tools** ở ô trống trang 100 mở trang 142 (nền sao, chữ F20 Tools, số phiên bản; ảnh 59102). Các ô: Hello BMW và Restart iDrive (nếu tick), **Snow** / **Rain** (dùng raAction 20 / 26 sẵn có của iDrive Appearance), Car picture (sắp có), Back; dòng trạng thái model 50. Khi có trang F20, ô Hello chuyển vào trang F20; Close / Cancel quay về trang F20. Meteor shower chưa có (iDriveDeck không có lệnh này). Đề xuất: https://claude.ai/artifact/81EqoTEYsRsdQvkZsp9Lxa.
- Ghép / cắt add-on theo khối chung cho mọi tổ hợp tick; 34 test bộ cài.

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
