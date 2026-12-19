# F20-release: đóng gói bộ cài F20 Tools

Tạo bộ cài **F20 Tools Installer** cho Windows và macOS, giống cách ID6Apps Installer của iDriveDeck được làm:
một chương trình Go duy nhất, mở một trang web trên máy (127.0.0.1) để tìm xe qua cáp ENET và làm việc qua SSH.

**v1.0.1.5:** bộ cài không còn cài plugin F20 Tools (không payload, không cần QNX). Các bước:
1 Kết nối, 2 **iDriveDeck add-ons** (trang F20 Tools, Hello BMW, trong iDrive Appearance; Restart hỏi trước bỏ từ v1.0.1.7),
3 Car picture finder (chỉ đọc), 4 CarPlay checker (chỉ đọc), 5 Headunit reader (chỉ đọc, HSFZ cổng 6801, chỉ gửi UDS 22; từ v1.0.1.8), 6 My Vehicle picture preview (chỉ giao diện, không cần xe; từ v1.0.1.10), 7 Background reader (chỉ đọc, SSH, sao chép file nền về `Downloads\BMW\F20-car-files`; từ v1.0.1.11). Bộ cài plugin cũ còn trong git tag v1.0.1.3.

## Thư mục

| File | Việc |
| --- | --- |
| `main.go` | Web server cục bộ (đường dẫn ngẫu nhiên, chỉ nhận yêu cầu từ chính trang đó), mở trình duyệt, chọn thao tác |
| `index.html` | Giao diện 6 bước |
| `enet.go` | Tìm xe (UDP 6811 trên 169.254.x.x) và mở SSH (thuật toán cũ, xác nhận fingerprint) |
| `remote.go` | Các thao tác file trên đầu iDrive qua SSH, chỉ trong `/var/opt/hmi/data/ID5` |
| `common.go` | Đường dẫn trên xe, kết quả, hàm phụ dùng chung |
| `addons.go` | iDriveDeck add-ons: đọc iDrive Appearance, tìm file gốc, ghép add-on, backup, đổi file an toàn |
| `hostpage/` | Ảnh 59101/59120 (Hello BMW), 59102 (trang F20 Tools, có số phiên bản) (700 px, `source/tools/make_hello_host.py`) |
| `picture.go`, `carplaycheck.go` | Car picture finder, CarPlay checker (chỉ đọc) |
| `preview.go` | My Vehicle picture preview (bước 6, chỉ giao diện, không cần xe): kiểm tra PNG 378x243 RGBA, đo vị trí xe; nền ô My Vehicle giả lập vẽ trong `index.html` |
| `coding.go`, `catalog.go`, `catalogs/`, `simgateway.go` | Headunit reader (chỉ đọc, HSFZ/UDS 22), tên tham số theo catalog CAFD (evocode, Apache-2.0), gateway giả cho test / `--simulate` |
| `simcar.go`, `simhost/` | Đầu iDrive giả trong bộ nhớ (có iDrive Appearance của iDriveDeck 0.7.20) cho test và `--simulate` |
| `addons_test.go`, `tools_test.go`, `coding_test.go`, `preview_test.go` | Test (danh sách: `source/native/tests/IDRIVEDECK-ADDONS-TEST-CASES.md`, `PICTURE-PREVIEW-TEST-CASES.md`) |
| `template/` | `Try-without-car.bat` (chạy với xe giả trên Windows), khung app macOS |
| `broadcast_*.go` | Bật broadcast cho Windows / macOS-Linux (chép từ iDriveDeck) |
| `build-release.sh` | Test, build 4 bản (Windows x64/ARM64, macOS Apple Silicon/Intel), nén zip |
| `README-USER.md` | Hướng dẫn cho người dùng, được chép vào zip |
| `Licenses/` | Giấy phép Go, golang.org/x, iDriveDeck (MIT) |

## Các bước phát hành

1. Đặt số phiên bản trong `../VERSION` (ví dụ 1.0.1.9), rồi `python3 ../source/tools/make_hello_host.py` để vẽ lại ảnh trang F20 (có số phiên bản).
2. Thử: `go test ./...` và `go run . --simulate` (thanh vàng SIMULATION, xe giả, không gửi gì ra mạng).
3. Build (WSL / Linux / macOS, cần Go): `sh build-release.sh 1.0.1.9 ../packages`.
   Kết quả: `F20Tools-Installer-v1.0.1.9-Windows.zip`, `...-macOS.zip`, `.sha256`. Trên Mac có `lipo` + `codesign`
   thì ra `F20 Tools Installer.app`; build từ Windows/WSL thì zip macOS chứa 2 chương trình riêng, chưa ký.
4. Dùng trên xe (xe đỗ, iDrive bật, cáp ENET, SSH tạm thời): theo `README-USER.md`. Apply là một bước thay đổi xe,
   cần chủ xe đồng ý.

## iDriveDeck add-ons làm gì trên xe

Chi tiết: `source/docs/iDriveDeck add-ons plan.md`.
1. **Check (chỉ đọc):** đọc `Plugins/DeckAppearance` (manifest, XML, zip ảnh), không chạy lệnh nào. Tìm **file gốc**:
   file đang chạy nếu chưa có add-on; nếu có thì backup trên xe có hash khớp (`F20-addons-*` hoặc `F20-hello-*` của v1.0.1.4);
   không có thì cắt chính xác phần add-on ra (phải ghép lại ra đúng file đang chạy, không thì từ chối). Kiểm tra ID của
   từng add-on còn trống trong file gốc; add-on không hợp thì chỉ khoá ô đó.
2. **Khoá:** `/var/opt/hmi/data/ID5/F20Tools-addons-lock` (còn khoá cũ `F20Tools-hello-lock` thì cũng dừng).
3. **Dựng** file mới = file gốc + add-on được tick (thứ tự cố định), tự kiểm tra: XML đọc được, cắt ra = gốc.
4. **Sao lưu** gốc trên máy tính và trên xe (`PluginBackups/F20-addons-<giờ>/` + `f20-addons.json`), đọc lại từng byte.
5. **Đổi file:** tải lên `F20Tools-tx-<ngẫu nhiên>/new-*`, đọc lại, đổi chỗ với file thật, đọc lại. Lỗi: trả file cũ.
6. Không tự khởi động lại iDrive: giữ núm âm lượng.

## Khác với bộ cài iDriveDeck

- Không nhúng mật khẩu SSH: người dùng tự nhập.
- Không cần chương trình phụ trên xe: chỉ dùng `cat`, `mv`, `mkdir`, `rmdir` có sẵn trên QNX.
  Chưa kiểm tra trên xe thật, nhất là việc truyền file nhị phân qua `cat`.

## Nguồn

Cấu trúc và phần tìm xe / SSH chuyển thể từ `source/tools/desktop-installer` của
[iDriveDeck](https://github.com/inotbarnacle/iDriveDeck) (MIT, `Licenses/iDriveDeck-LICENSE`).
`broadcast_unix.go`, `broadcast_windows.go` chép nguyên.
