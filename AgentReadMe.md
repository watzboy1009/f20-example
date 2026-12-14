# AgentReadMe: cài và gỡ F20 Tools

> **v1.0.1.5:** Hello BMW và Restart iDrive không còn trong plugin F20 Tools. Chúng là add-on trong iDrive Appearance
> của iDriveDeck, cài bằng bộ cài (bước 2 "iDriveDeck add-ons", xem `F20-release/README-USER.md`). Phần dưới đây chỉ
> dành cho plugin F20 Tools (effects / Car picture), khi có bản build QNX; plugin không còn `f20-restart-qnx`.

Mọi bước: xe đỗ, iDrive bật, nối ENET, chủ xe đã đồng ý. Ghi lại mọi đường dẫn sao lưu.

## Kiểm tra trước
1. Kiểm tra (chỉ đọc): firmware, màn hình 1280x480, thư mục Plugins, connector 141 chưa có app nào dùng (`grep -l '<id>141</id>' /var/opt/hmi/data/ID5/Plugins/*/*.manifest`).
2. Nếu `/var/opt/hmi/data/ID5/Plugins/F20Tools` đã có (bản cũ): chuyển nó sang
   `/var/opt/hmi/data/ID5/PluginBackups/F20Tools-<ngày giờ>` trước. Không để 2 bản F20 Tools.

## Cài đặt
1. Tải thư mục `out/F20Tools` lên **thư mục tạm ngoài Plugins**, ví dụ `/var/opt/hmi/data/ID5/F20Tools-staging/F20Tools`.
2. `chmod 755` cho `F20Tools` (và `f20-effects-qnx` nếu build với `--effects`).
3. Tải ngược từng file về máy tính, so SHA-256 với `out/F20Tools.sha256`. Khác → xoá thư mục tạm, làm lại.
4. Chuyển vào Plugins: `mv /var/opt/hmi/data/ID5/F20Tools-staging/F20Tools /var/opt/hmi/data/ID5/Plugins/`.
5. `ls -l /var/opt/hmi/data/ID5/Plugins/F20Tools` để chắc đủ file.
6. Giữ núm âm lượng tới khi iDrive tắt màn. Sau khi lên lại, kiểm tra My Vehicle → F20 Tools.

## Gỡ cài đặt
1. Chuyển (không xoá) `Plugins/F20Tools` sang `/var/opt/hmi/data/ID5/PluginBackups/F20Tools-<ngày giờ>`.
2. `ls /var/opt/hmi/data/ID5/Plugins` để chắc các app khác còn nguyên.
3. Giữ núm âm lượng để khởi động lại. Mục F20 Tools biến mất.

Khôi phục: chuyển thư mục từ PluginBackups về Plugins rồi khởi động lại.
