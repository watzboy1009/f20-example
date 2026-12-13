# AgentReadMe: cài và gỡ F20 Tools

Mọi bước: xe đỗ, iDrive bật, nối ENET, chủ xe đã đồng ý. Ghi lại mọi đường dẫn sao lưu.

## Kiểm tra trước
1. Làm bước 5 trong [source/docs/Restart iDrive plan.md](source/docs/Restart%20iDrive%20plan.md): firmware, màn hình, Plugins, connector 141 còn trống.
2. Nếu `/var/opt/hmi/data/ID5/Plugins/F20Tools` đã có (bản cũ): chuyển nó sang
   `/var/opt/hmi/data/ID5/PluginBackups/F20Tools-<ngày giờ>` trước. Không để 2 bản F20 Tools.

## Cài đặt
1. Tải thư mục `out/F20Tools` lên **thư mục tạm ngoài Plugins**, ví dụ `/var/opt/hmi/data/ID5/F20Tools-staging/F20Tools`.
2. `chmod 755` cho `F20Tools` và `f20-restart-qnx`.
3. Tải ngược từng file về máy tính, so SHA-256 với `out/F20Tools.sha256`. Khác → xoá thư mục tạm, làm lại.
4. Chuyển vào Plugins: `mv /var/opt/hmi/data/ID5/F20Tools-staging/F20Tools /var/opt/hmi/data/ID5/Plugins/`.
5. `ls -l /var/opt/hmi/data/ID5/Plugins/F20Tools` để chắc đủ file.
6. Giữ núm âm lượng tới khi iDrive tắt màn. Sau khi lên lại, kiểm tra My Vehicle → F20 Tools.

## Gỡ cài đặt
1. Chuyển (không xoá) `Plugins/F20Tools` sang `/var/opt/hmi/data/ID5/PluginBackups/F20Tools-<ngày giờ>`.
2. `ls /var/opt/hmi/data/ID5/Plugins` để chắc các app khác còn nguyên.
3. Giữ núm âm lượng để khởi động lại. Mục F20 Tools biến mất.

Khôi phục: chuyển thư mục từ PluginBackups về Plugins rồi khởi động lại.
