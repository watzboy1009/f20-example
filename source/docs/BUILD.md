# Build

- Test máy tính: `cd source/native && make -f host-test.mk test` (g++, Python 3).
- Giao diện: `cd source && python3 tools/make_f20tools.py [--with-effects] [--preview file.png]` (Pillow).
- iDriveDeck add-ons (Hello BMW, Restart iDrive hỏi trước): không cần build gì cho xe, nằm trong bộ cài (`F20-release`).
- Plugin F20 Tools cho xe: `sh source/native/build.sh [--effects]`. Cần QNX SDP 6.5 Linux x86 + ARM GCC 4.4.2 có bản quyền
  (`QNX_HOST`, `QNX_TARGET`, `QNX_CONFIGURATION` nếu khác `/opt/qnx650`) và 2 file framework của xe trong
  `source/native/frameworks/` (hoặc `NBTEVO_FRAMEWORKS_DIR`). Hiệu ứng (`--effects`) cần thêm header EGL/GLES2 của QNX.
- Chi tiết toolchain và kiểm tra tương thích firmware: xem `source/docs/BUILD.md` và `PORTING.md` của iDriveDeck.
