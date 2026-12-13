# Car picture plan (đề xuất, chưa làm)

Mục tiêu: đổi hình chiếc BMW mặc định trong ô **My Vehicle** (màn hình chính iDrive) thành hình Tobi chọn,
và luôn khôi phục được hình gốc. Ảnh phác thảo: `images/car-picture/car-picture-proposal.png`.

## Nguồn tham khảo đã đọc (iDriveDeck, chỉ đọc)
- iDriveDeck từng có công cụ đổi hình xe (`src/picture_tool.c`, `mtools-picture-qnx`). Mã của công cụ này **không có**
  trong bản iDriveDeck-main và `packages/appearance.zip` của Tobi, chỉ còn được nhắc trong chú thích.
- Còn lại và dùng được làm mẫu:
  - `appearance/picture_guard.h`: cơ chế "thử việc". Sau khi đổi hình, đếm số lần iDrive khởi động. Nếu 3 lần liền
    iDrive không chạy nổi 1 phút thì lần sau **tự đặt lại hình gốc**. Sau 3 lần khởi động khoẻ thì kết thúc thử việc.
  - `appearance/accent_tool.c` (đổi màu accent, cùng cách làm với hình xe):
    - chỉ nhận file gốc đúng SHA-256 của BMW;
    - lưu bản gốc trước khi ghi;
    - ghi file thử việc trước khi ghi file hệ thống;
    - chỉ mở quyền ghi `/fs/sda0` (`mount -uw`) trong lúc ghi rồi trả về chỉ đọc (`mount -ur`);
    - mỗi file ghi qua file tạm, fsync, rename, đọc lại so sánh; lỗi thì trả **mọi** file về bản gốc.
- File giao diện BMW nằm ở `/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l/...` (bản sao thứ hai ở `/fs/sda0/repository/istep/...`).
  **Chưa biết chính xác file nào là hình xe** trên F20 118i của Tobi: phải tìm trên xe (bước 1).

## Giải pháp đề xuất

| Bước | Việc | Đụng xe? |
|---|---|---|
| 1 | Tìm file hình xe: chạy lệnh chỉ đọc qua SSH (`find` trong `ro/bmw/id6l`, kích thước, SHA-256), chép các file ứng viên về PC để xác định đúng file | Chỉ đọc, cần Tobi đồng ý |
| 2 | Bộ cài trên PC có tab **Car picture**: chọn ảnh, tự cắt/đổi cỡ/định dạng giống file gốc (PNG, nền trong suốt), xem trước trong khung My Vehicle | Không |
| 3 | Chương trình `f20-picture-qnx` trên xe làm theo đúng các bước an toàn ở trên, cộng thêm cơ chế thử việc | Có, mỗi lần cần Tobi đồng ý |
| 4 | Ô **Car picture** trong F20 Tools: hiện "Factory" / "Custom", bấm 2 lần để khôi phục hình gốc ngay trên xe | Có |
| 5 | Bộ cài: nút **Restore factory picture**; khi gỡ F20 Tools cũng khôi phục hình gốc trước | Có |

Mỗi lần đổi hay khôi phục hình đều cần restart iDrive.

## Rủi ro
- Đây là lần đầu F20 Tools **ghi vào phân vùng hệ thống**. Nếu hình sai định dạng, iDrive có thể không khởi động được.
  Cơ chế thử việc chỉ cứu được khi iDrive còn chạy tới lúc nạp plugin.
- Cập nhật phần mềm iDrive (iStep) có thể ghi đè hình hoặc lệch SHA-256. Khi đó công cụ từ chối và không ghi gì.
- Hình xe có thể khác nhau theo mã xe / đời firmware. Bước 1 sẽ cho biết chính xác.

## Thứ tự làm (theo quy trình dev → test → simulate → run → package)
Bước 1 (tìm file, chỉ đọc) → code bước 2–5 kèm test trên PC (xe giả, file giả, giả lập mất điện / ghi lỗi / 3 lần
khởi động hỏng) → simulator → chạy thử → đóng gói. Chỉ thử trên xe khi Tobi đồng ý.
