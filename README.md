# F20 Tools

App riêng cho BMW iDrive 6 (NBT Evo ID6), thêm mục **F20 Tools** trong *My Vehicle*.
Cấu trúc thư mục theo iDriveDeck-main. **Phiên bản hiện tại: v1.0.1.9** (file `VERSION`, hiện ở góc phải trang F20 Tools).

Trang F20 Tools và Hello BMW trong My Vehicle > iDrive Appearance (v1.0.1.7, mô phỏng):

![F20 Tools page](test-reports/sim-f20page.png)

| Phiên bản | Nội dung | Trạng thái |
| --- | --- | --- |
| v0.1 | Restart iDrive trong plugin (bấm 2 lần trong 5 giây) | Đã bỏ ở v1.0.1.5 (thay bằng add-on), mã cũ ở tag v1.0.1.3 |
| v1.0.1 | Hello BMW trong plugin (trang 102) | Đã bỏ ở v1.0.1.5 (thay bằng add-on), mã cũ ở tag v1.0.1.3 |
| **v1.0.1.4** | **Hello BMW qua iDriveDeck**: nút Hello BMW trong My Vehicle > iDrive Appearance, không cần QNX | Bộ cài + test + simulator xong, chưa thử trên xe |
| **v1.0.1.5** | **iDriveDeck add-ons**: Hello BMW + **Restart iDrive hỏi trước** (nút Restart sẵn có của iDrive Appearance mở trang "Restart iDrive?"), tick + Apply, không cần QNX. Restart + Hello **bỏ khỏi plugin F20 Tools**; bộ cài không còn cài plugin | Bộ cài + test + simulator xong, chưa thử trên xe |
| **v1.0.1.6** | **Trang F20 Tools trong iDrive Appearance**: nút F20 Tools mở trang F20 (nền sao, version) với Hello BMW, Snow, Rain, Car picture (sắp có), Back. Không cần QNX | Bộ cài + test + simulator xong, chưa thử trên xe |
| **v1.0.1.9** | **Đổi tên Coding reader → Headunit reader** | Bộ cài + test + simulator xong, chưa thử trên xe |
| **v1.0.1.8** | **Headunit reader** (chỉ đọc): đọc coding các module qua ENET cổng 6801, chỉ gửi UDS 22, hiện hex + tên CAFD + tên tham số khi có catalog | Bộ cài + test + simulator xong, chưa thử trên xe |
| **v1.0.1.7** | **Bỏ add-on Restart iDrive hỏi trước** (iDrive Appearance đã có nút Restart iDrive). Apply gỡ nó khỏi xe đã cài bản cũ | Bộ cài + test + simulator xong, chưa thử trên xe |
| v0.2 | Hiệu ứng màn hình: Snow / Rain / Meteor shower, mỗi lần một hiệu ứng | Mã + test xong, bật bằng `--effects` |
| v0.3 | Car picture: cài ảnh xe từ USB / khôi phục | Chưa làm; trang F20 Tools chỉ còn ô Car picture (placeholder). Bộ cài có Car picture finder (chỉ đọc) |

Trang của plugin F20 Tools riêng (chưa cài được lên xe: cần QNX SDP 6.5):

![F20 Tools plugin](test-reports/f20tools-page-v1.0.1.7.png)

## Đọc gì trước

1. [Quick Start.md](Quick%20Start.md): tóm tắt 1 trang.
2. [source/docs/iDriveDeck add-ons plan.md](source/docs/iDriveDeck%20add-ons%20plan.md): **Trang F20 Tools, Hello BMW trong iDrive Appearance (v1.0.1.5–v1.0.1.7)**.
3. [source/docs/Hello BMW via iDriveDeck plan.md](source/docs/Hello%20BMW%20via%20iDriveDeck%20plan.md): chi tiết Hello BMW trong iDrive Appearance (v1.0.1.4).
4. [F20-release/README-USER.md](F20-release/README-USER.md): dùng bộ cài.
5. [source/docs/Car picture plan.md](source/docs/Car%20picture%20plan.md): kế hoạch Car picture.
6. [source/docs/Add-on platform plan.md](source/docs/Add-on%20platform%20plan.md): kế hoạch nền tảng add-on (không cần QNX, đề xuất).
7. [AgentReadMe.md](AgentReadMe.md): cài đặt / gỡ plugin trên xe.

Tài liệu Restart iDrive / Hello BMW bản trong plugin (đã bỏ ở v1.0.1.5) còn trong git tag v1.0.1.3.

## Thư mục

```
F20Tools-main/
├── README.md, Quick Start.md, AgentReadMe.md, CHANGELOG.md
├── images/                      ảnh phác thảo (Car picture)
├── F20-release/                 bộ cài Windows/macOS (Go): tìm xe qua ENET + SSH, iDriveDeck add-ons, Car picture finder, CarPlay checker, Headunit reader
├── VERSION                    số phiên bản (1.0.1.9), make_f20tools.py đọc file này
├── packages/                    nơi để gói plugin khi build được (đang trống)
└── source/
    ├── AGENTS.md                quy tắc làm việc
    ├── docs/                    iDriveDeck add-ons plan, Hello BMW via iDriveDeck plan, Car picture plan, BUILD
    ├── third-party/             giấy phép iDriveDeck (MIT)
    ├── tools/make_f20tools.py   sinh giao diện RHMI + kho ảnh + ảnh mô phỏng
    ├── tools/make_hello_host.py ảnh Hello BMW cho iDrive Appearance + ảnh mô phỏng các trang add-on
    └── native/
        ├── build.sh             build cho xe (cần QNX SDP 6.5)
        ├── host-test.mk         test trên máy tính
        ├── manifests/           F20Tools.manifest, F20Tools.xml, F20Tools_ALL_Images.zip
        ├── sdk/bmw_list.h       header SDK dựng lại (từ iDriveDeck)
        ├── src/plugins/         f20_tools.cpp: plugin
        ├── src/effects/         snow.c, weather.h: hiệu ứng (từ iDriveDeck)
        ├── src/common/          plugin_factory.h, f20_spawn.h
        ├── tests/               test với framework BMW giả, check_layout.py, IDRIVEDECK-ADDONS-TEST-CASES.md
        └── simulator/           README: cách thử add-on không cần xe (bộ cài --simulate, ảnh mô phỏng)
```

## Nguồn và giấy phép

Một phần mã được chép / chuyển thể từ [iDriveDeck](https://github.com/inotbarnacle/iDriveDeck) (MIT):
`sdk/bmw_list.h`, `tests/fake_bmw.*`, `src/effects/*`, cách khởi chạy tiến trình phụ, và file iDrive Appearance
trong `F20-release/simhost/` (xe giả). Từ v1.0.1.7 không còn add-on Restart: dùng nút Restart iDrive sẵn có của iDrive Appearance.
Giữ nguyên thông báo bản quyền trong [source/third-party/](source/third-party/). Giấy phép cho phần của F20 Tools
do bạn chọn (chưa đặt).
