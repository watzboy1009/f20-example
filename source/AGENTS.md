# Quy tắc làm việc (theo tinh thần iDriveDeck)

- Test trên máy tính trước (`native/host-test.mk`). Không cần xe cho bước này.
- Mọi việc trên xe làm khi xe đỗ, iDrive bật, nối ENET. Hỏi chủ xe trước mỗi lần cài, khởi động lại hay ghi gì lên xe.
- Chỉ đọc khi tìm hiểu xe. Không ghi ECU trong F20 Tools.
- Giữ ID (action, model, image, connector 141) khớp giữa `tools/make_f20tools.py`, `manifests/` và `src/plugins/f20_tools.cpp`.
- Không commit / chia sẻ: 2 file framework của xe, bộ QNX và giấy phép, VIN, khoá SSH, dữ liệu chụp từ xe.
- Trong plugin không dùng phép chia số nguyên (GCC 4.4.2 cần hàm mà libc trên xe không có).
