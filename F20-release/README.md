# F20-release: đóng gói bộ cài F20 Tools

Tạo bộ cài **F20 Tools Installer** cho Windows và macOS, giống cách ID6Apps Installer của iDriveDeck được làm:
một chương trình Go duy nhất, bên trong nhúng sẵn thư mục `F20Tools`, mở một trang web trên máy (127.0.0.1)
để tìm xe qua cáp ENET, kiểm tra và cài / gỡ qua SSH.

## Thư mục

| File | Việc |
| --- | --- |
| `main.go` | Web server cục bộ (đường dẫn ngẫu nhiên, chỉ nhận yêu cầu từ chính trang đó), mở trình duyệt |
| `index.html` | Giao diện: kết nối → xác nhận fingerprint → kiểm tra → cài / gỡ |
| `enet.go` | Tìm xe (UDP 6811 trên 169.254.x.x) và mở SSH (thuật toán cũ, xác nhận fingerprint) |
| `remote.go` | Các thao tác file trên đầu iDrive qua SSH, chỉ trong `/var/opt/hmi/data/ID5` |
| `install.go` | Kiểm tra, cài, gỡ (khoá, thư mục tạm, đọc lại từng byte, sao lưu, tự khôi phục khi lỗi) |
| `install_test.go` | Test với đầu iDrive giả trong bộ nhớ |
| `broadcast_*.go` | Bật broadcast cho Windows / macOS-Linux (chép từ iDriveDeck) |
| `stage-payload.py` | Chép bản build vào `payload/` và ghi `payload/build.json` |
| `build-release.sh` | Test, build 4 bản (Windows x64/ARM64, macOS Apple Silicon/Intel), nén zip |
| `payload/` | Nơi chứa app được nhúng vào bộ cài (đang trống) |
| `template/Info.plist` | Khung app macOS |
| `README-USER.md` | Hướng dẫn cho người dùng, được chép vào zip |
| `Licenses/` | Giấy phép Go, golang.org/x, iDriveDeck (MIT) |

## Các bước phát hành

**1. Build app cho xe** (cần QNX SDP 6.5, xem `source/docs/Restart iDrive plan.md` bước 4–7):
```
sh source/native/build.sh            # ra source/native/out/F20Tools + F20Tools.sha256
```

**2. Đưa bản build vào bộ cài:**
```
cd F20-release
python3 stage-payload.py --version 0.1
```
Script kiểm tra đủ file, khớp `F20Tools.sha256`, và ghi lại **hash 2 file framework** dùng để build.
Bộ cài sẽ từ chối xe có framework khác.

**3. Build bộ cài** (WSL / Linux / macOS, cần Go; Go tự tải đúng phiên bản theo `go.mod`):
```
sh build-release.sh 0.1 ../packages
```
Kết quả: `packages/F20Tools-Installer-v0.1-Windows.zip`, `...-macOS.zip` và file `.sha256`.
Trên Mac có `lipo` + `codesign` thì ra `F20 Tools Installer.app`; build từ Windows/WSL thì zip macOS chứa
2 chương trình riêng (Apple Silicon và Intel), chưa ký.

**4. Thử trước khi dùng trên xe:**
- `go test ./...` (cũng chạy trong bước 3).
- Mở bộ cài, bấm **Kết nối** khi chưa nối xe → phải báo lỗi rõ ràng, không treo.

**5. Cài lên xe** (xe đỗ, iDrive bật, cáp ENET, SSH tạm thời đã bật): làm theo `README-USER.md`.
Mỗi lần cài là một bước thay đổi xe, cần chủ xe đồng ý.

## Bộ cài làm gì trên xe

1. **Kiểm tra (chỉ đọc):** firmware, `uname` (từ chối máy tách node `hu-jacinto`), cỡ màn hình
   (khác 1280×480 chỉ cảnh báo), hash 2 framework phải khớp `build.json`, chưa có khoá cài dở,
   connector 141 chưa bị app khác dùng.
2. **Khoá:** tạo `/var/opt/hmi/data/ID5/F20Tools-install-lock` (có rồi thì dừng).
3. **Tải lên** vào `/var/opt/hmi/data/ID5/F20Tools-tx-<ngẫu nhiên>/new-F20Tools`, đặt quyền 755 cho
   chương trình, 644 cho file còn lại, **đọc lại từng file và so từng byte**.
4. **Sao lưu** bản đang cài (nếu có) sang `/var/opt/hmi/data/ID5/PluginBackups/F20Tools-<ngày giờ>`.
5. **Đưa vào** `Plugins/F20Tools`, đọc lại lần nữa. Lỗi ở bất kỳ bước nào: gỡ bản mới, trả bản cũ về.
6. Dọn thư mục tạm, bỏ khoá. **Không tự khởi động lại iDrive**: giữ núm âm lượng.

Gỡ: chuyển `Plugins/F20Tools` sang `PluginBackups/F20Tools-<ngày giờ>` (không xoá).

## Khác với bộ cài iDriveDeck

- Không nhúng mật khẩu SSH: người dùng tự nhập.
- Chỉ chấp nhận đúng cặp framework đã dùng để build (iDriveDeck dùng danh sách nhiều firmware đã duyệt).
- Không cần chương trình phụ `gaugedeck-fileops` trên xe: chỉ dùng `cat`, `mv`, `mkdir`, `chmod`, `rmdir`
  có sẵn trên QNX. Chưa kiểm tra trên xe thật, nhất là việc truyền file nhị phân qua `cat`.

## Nguồn

Cấu trúc và phần tìm xe / SSH chuyển thể từ `source/tools/desktop-installer` của
[iDriveDeck](https://github.com/inotbarnacle/iDriveDeck) (MIT, `Licenses/iDriveDeck-LICENSE`).
`broadcast_unix.go`, `broadcast_windows.go` chép nguyên.
