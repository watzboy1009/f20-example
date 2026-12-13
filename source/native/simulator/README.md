# Simulator: Restart iDrive + Hello BMW trên máy tính

Chạy **mã plugin thật** (`src/plugins/f20_tools.cpp`) với iDrive giả và đồng hồ ảo. Không kết nối xe,
không khởi động lại gì thật. Ô "Restart iDrive" được vẽ bằng chữ trong cửa sổ dòng lệnh.

## Chạy trên Windows (qua WSL)

1. Lần đầu: mở PowerShell, chạy `wsl --install`, khởi động lại máy, mở **Ubuntu** từ menu Start, đặt tên và mật khẩu.
2. Trong Ubuntu:
   ```
   sudo apt update && sudo apt install -y g++ make python3
   cd /mnt/c/Users/User/Downloads/F20Tools-main/source/native
   make -f host-test.mk sim
   ./build/restart-sim            # tự bấm thử
   ./build/restart-sim --demo     # xem kịch bản mẫu chạy tự động
   ```

## Lệnh

| Gõ | Việc |
| --- | --- |
| `p` hoặc Enter | Bấm Restart iDrive |
| `w 3` | Chờ 3 giây (giờ ảo, chạy ngay) |
| `o` / `l` | Mở / rời trang F20 Tools |
| `h` | Bấm ô Hello BMW (mở trang toàn màn hình) |
| `c` | Bấm Close (quay lại F20 Tools) |
| `f` | Bật/tắt giả lập "chương trình khởi động lại không chạy được" |
| `e` | Giả lập chương trình chạy xong mà iDrive không khởi động lại |
| `q` | Thoát |

Khi khởi động lại thành công, sau 1,5 giây ảo màn hình "tắt", iDrive "khởi động lại" và số lần khởi động tăng lên.

## Thử nhanh các tình huống
- Bình thường: `p`, `w 1`, `p`, `w 2`
- Để quá hạn: `p`, `w 6`, `p` (chỉ hỏi lại)
- Rời trang khi đang hỏi: `p`, `l`
- Lỗi thiếu file: `f`, `p`, `p`
- Hello BMW: `o`, `h`, `c`
- Mở Hello khi Restart đang hỏi: `p`, `h`, `c` (câu hỏi bị huỷ)
