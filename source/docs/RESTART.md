# Đề xuất: Restart iDrive (v0.1)

## Mục tiêu
Một nút trong F20 Tools khởi động lại đầu iDrive, thay cho việc giữ núm âm lượng.

## Cách làm đề xuất (giống iDriveDeck đã chạy trên xe)

```
Bấm "Restart iDrive"
  └─ plugin F20Tools (trong HMI)       lần 1: hiện "Press again to restart", đặt hẹn 5 giây
                                        hết 5 giây: về "asks first"
     bấm lần 2 trong 5 giây
  └─ plugin chạy tiến trình phụ        /var/opt/hmi/data/ID5/Plugins/F20Tools/f20-restart-qnx
       └─ sync()                        ghi hết dữ liệu đang chờ xuống bộ nhớ
       └─ sysmgr_reboot()               khởi động lại đầu iDrive (QNX)
  └─ plugin theo dõi tiến trình 100 ms/lần; nếu nó thoát mà iDrive vẫn chạy: "iDrive did not restart"
```

Vì sao chạy tiến trình phụ thay vì gọi thẳng trong plugin: plugin chạy bên trong HMI, nếu treo thì treo cả iDrive.
Tiến trình phụ chạy riêng, plugin không phải chờ.

## Các lựa chọn

| | Cách | Ưu | Nhược |
| --- | --- | --- | --- |
| **A (đề xuất)** | `sysmgr_reboot()` khởi động lại cả đầu iDrive | Giống hệt giữ núm âm lượng; iDriveDeck đã dùng trên xe | Mất ~1 phút; nhạc, bản đồ, camera tắt trong lúc đó |
| B | Chỉ khởi động lại tiến trình HMI | Nhanh hơn | Chưa ai kiểm chứng trên NBT Evo, dễ làm iDrive kẹt màn đen |

Xác nhận: **bấm 2 lần trong 5 giây** (đề xuất, đơn giản, test được) hoặc hộp thoại popup Yes/No của iDrive
(đẹp hơn nhưng cần tìm đúng cấu trúc `popupHmiState` trên xe, để v0.2).

## Giới hạn và an toàn
- Plugin không biết xe đang chạy hay đỗ (v0.1 không đọc dữ liệu xe). **Chỉ dùng khi xe đỗ.** Có thể thêm kiểm tra
  tốc độ = 0 qua OBD ở bản sau (giống worker của LaunchDeck).
- Không ghi file hệ thống nào. Nếu F20 Tools lỗi, gỡ bằng cách chuyển thư mục `F20Tools` ra khỏi Plugins (AgentReadMe).
- Nhật ký: `/dev/shmem/f20-tools.log` (mất sau khi khởi động lại).

## Đã kiểm tra trên máy tính (`native/host-test.mk`)
21 test case (happy + edge) trong `native/tests/RESTART-TEST-CASES.md`, đều đạt; tự bấm thử bằng `native/simulator/`.
Rời trang hoặc iDrive đóng plugin khi đang hỏi thì huỷ câu hỏi.
Chưa kiểm tra: build bằng QNX, nạp trên xe, khởi động lại thật.
