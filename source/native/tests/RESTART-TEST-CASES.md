# Restart iDrive: danh sách test case

Chạy: `cd source/native && make -f host-test.mk restart-cases` (mã: `test_restart_cases.cpp`).
Test dùng mã plugin thật, với iDrive giả, tiến trình giả và đồng hồ ảo: 5 giây chờ chạy trong tích tắc,
không có gì thật sự khởi động lại.

## Happy case

| ID | Tình huống | Kết quả mong đợi |
| --- | --- | --- |
| H1 | Mở trang | Ô ghi "asks first", không chạy gì |
| H2 | Bấm 1 lần | "Press again to restart", không khởi động lại |
| H3 | Bấm lần 2 sau 1 giây | Chạy `f20-restart-qnx` đúng 1 lần, "Restarting iDrive..." |
| H4 | Bấm lần 2 ở giây 4,9 | Vẫn khởi động lại |
| H5 | Bấm 1 lần rồi để yên 5 giây | Về "asks first", không khởi động lại |
| H6 | Kiểm tra lệnh được chạy | Đúng đường dẫn `/var/opt/hmi/data/ID5/Plugins/F20Tools/f20-restart-qnx`, không tham số |

## Edge case

| ID | Tình huống | Kết quả mong đợi |
| --- | --- | --- |
| E1 | Bấm lần 2 đúng ở giây 5,0 | Cửa sổ đã đóng: chỉ hỏi lại, không khởi động lại |
| E2 | Bấm, để hết hạn, bấm, bấm | Khởi động lại đúng 1 lần |
| E3 | Bấm 3 lần liên tiếp | Chỉ 1 lần khởi động lại |
| E4 | Bấm liên tục trong lúc đang khởi động lại | Bỏ qua, vẫn chỉ 1 lần |
| E5 | Chương trình khởi động lại không chạy được (thiếu file) | "Could not start the restart"; lần bấm sau lại hỏi trước |
| E6 | Chương trình chạy xong nhưng iDrive không khởi động lại | "iDrive did not restart"; có thể thử lại |
| E7 | Hẹn giờ 5 giây cũ tới hạn khi đang có câu hỏi mới | Không huỷ câu hỏi mới |
| E8 | Rời trang khi đang hỏi | Huỷ câu hỏi; quay lại bấm thì hỏi lại từ đầu |
| E9 | Trang hiện lại (không rời) khi đang hỏi | Không huỷ |
| E10 | iDrive đóng plugin khi đang hỏi | Không khởi động lại, về "asks first" |
| E11 | Câu hỏi hết hạn | Không còn hẹn giờ nào chạy ngầm |
| E12 | Sau khi khởi động lại thất bại | Ngừng theo dõi, không còn hẹn giờ |
| E13 | Bấm các nút hiệu ứng trong v0.1 | Không làm gì |
| E14 | Tin nhắn hẹn giờ lạ | Chuyển cho iDrive xử lý, không đụng tới |
| E15 | 50 lần hỏi rồi để hết hạn | Trạng thái đúng, không rò hẹn giờ |

## Hello BMW (v1.0.1)

| ID | Tình huống | Kết quả mong đợi |
| --- | --- | --- |
| H7 | Mở Hello BMW rồi Close | Trang F20 Tools vẫn "asks first", không chạy gì |
| E16 | Restart đang hỏi, mở Hello BMW, Close | Câu hỏi bị huỷ; bấm Restart chỉ hỏi lại |
| E17 | Action 41/43 lỡ gửi xuống plugin | Không có gì xảy ra |

Tổng: 24 case (7 happy, 17 edge).

## Chưa kiểm tra được trên máy tính
Bản build QNX nạp được trên xe, `sysmgr_reboot()` thật sự khởi động lại, giao diện hiển thị đúng vị trí.
Những điểm này kiểm tra ở bước 9 của `docs/Restart iDrive plan.md`.
