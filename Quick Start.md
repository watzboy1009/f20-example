# Quick Start

1. Trên máy tính (WSL Ubuntu): `cd source/native && make -f host-test.mk test`. Phải thấy `all passed` 2 lần và `XML OK`.
2. Có QNX SDP 6.5 hợp lệ + 2 file framework của xe trong `source/native/frameworks/`, chạy `sh source/native/build.sh`.
3. Làm theo [source/docs/Restart iDrive plan.md](source/docs/Restart%20iDrive%20plan.md) từ bước 6 để cài `out/F20Tools` lên xe khi đỗ xe.
4. Trên xe: My Vehicle → F20 Tools → Restart iDrive, bấm 2 lần trong 5 giây.
