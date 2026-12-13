# F20 Tools

App riêng cho BMW iDrive 6 (NBT Evo ID6), thêm mục **F20 Tools** trong *My Vehicle*.
Cấu trúc thư mục theo iDriveDeck-main.

![F20 Tools v0.1](images/f20tools-v0.1-preview.png)

| Phiên bản | Nội dung | Trạng thái |
| --- | --- | --- |
| **v0.1** | **Restart iDrive** (bấm 2 lần trong 5 giây mới khởi động lại) | Mã + test trên máy tính xong, chưa build cho xe |
| v0.2 | Hiệu ứng màn hình: Snow / Rain / Meteor shower, mỗi lần một hiệu ứng | Mã + test xong, bật bằng `--effects` |
| v0.3 | Car picture: cài ảnh xe từ USB / khôi phục | Chưa làm (ghi vào file hệ thống, cần thiết kế an toàn riêng) |

Bản đầy đủ dự kiến (ảnh mô phỏng, nút thật do iDrive tự vẽ theo kiểu của nó):

![F20 Tools đầy đủ](images/f20tools-full-preview.png)

## Đọc gì trước

1. [Quick Start.md](Quick%20Start.md): tóm tắt 1 trang.
2. [source/docs/Restart iDrive plan.md](source/docs/Restart%20iDrive%20plan.md): **quy trình từng bước** từ máy tính tới xe.
3. [source/docs/RESTART.md](source/docs/RESTART.md): đề xuất thiết kế Restart iDrive.
4. [AgentReadMe.md](AgentReadMe.md): cài đặt / gỡ trên xe.

## Thư mục

```
F20Tools-main/
├── README.md, Quick Start.md, AgentReadMe.md, CHANGELOG.md
├── images/                      ảnh mô phỏng giao diện
├── F20-release/                 bộ cài Windows/macOS (Go): đóng gói, tìm xe, cài/gỡ qua ENET + SSH
├── packages/                    gói đã build để cài (đang trống)
└── source/
    ├── AGENTS.md                quy tắc làm việc
    ├── docs/                    Restart iDrive plan, RESTART, BUILD
    ├── third-party/             giấy phép iDriveDeck (MIT)
    ├── tools/make_f20tools.py   sinh giao diện RHMI + kho ảnh + ảnh mô phỏng
    └── native/
        ├── build.sh             build cho xe (cần QNX SDP 6.5)
        ├── host-test.mk         test trên máy tính
        ├── manifests/           F20Tools.manifest, F20Tools.xml, F20Tools_ALL_Images.zip
        ├── sdk/bmw_list.h       header SDK dựng lại (từ iDriveDeck)
        ├── src/plugins/         f20_tools.cpp: plugin
        ├── src/workers/         f20_restart.c: chương trình khởi động lại
        ├── src/effects/         snow.c, weather.h: hiệu ứng (từ iDriveDeck)
        ├── src/common/          plugin_factory.h, f20_spawn.h
        ├── tests/               test với framework BMW giả + RESTART-TEST-CASES.md (happy / edge case)
        └── simulator/           mô phỏng Restart iDrive chạy trên máy tính (README bên trong)
```

## Nguồn và giấy phép

Một phần mã được chép / chuyển thể từ [iDriveDeck](https://github.com/inotbarnacle/iDriveDeck) (MIT):
`sdk/bmw_list.h`, `tests/fake_bmw.*`, `src/effects/*`, và cách khởi chạy tiến trình phụ, cách khởi động lại.
Giữ nguyên thông báo bản quyền trong [source/third-party/](source/third-party/). Giấy phép cho phần của F20 Tools
do bạn chọn (chưa đặt).
