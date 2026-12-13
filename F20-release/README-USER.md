# F20 Tools Installer

## Trước khi cài
1. Đỗ xe, bật iDrive, nối máy tính với xe bằng cáp ENET.
2. Mở **Bavarian SSH Client**, chọn **Enable SSH**, chờ báo đã bật. SSH tạm thời mất khi iDrive khởi động lại.

## Cài
1. Giải nén. Windows: mở `x64\F20ToolsInstaller.exe` (máy Intel/AMD) hoặc `arm64\...` (Windows on ARM).
   macOS: mở `F20 Tools Installer.app` (hoặc `F20ToolsInstaller-AppleSilicon` / `-Intel`).
2. Trang cài đặt mở trong trình duyệt. Bấm **Tìm xe tự động** (hoặc nhập IP đầu iDrive), nhập mật khẩu SSH, bấm **Kết nối**.
3. So **fingerprint** với lần trước bạn kết nối xe này, rồi tick xác nhận.
4. Bấm **Kiểm tra tương thích**. Chỉ cài khi báo "Sẵn sàng cài".
5. Tick "Xe đang đỗ...", bấm **Cài F20 Tools**. Ghi lại đường dẫn sao lưu nếu có.
6. Giữ núm âm lượng tới khi iDrive tắt màn. Sau khi lên lại: My Vehicle → **F20 Tools**.

## Gỡ
Làm bước 1–4, tick "Xe đang đỗ...", bấm **Gỡ F20 Tools**, rồi giữ núm âm lượng để khởi động lại.
Bản đã gỡ nằm trong `/var/opt/hmi/data/ID5/PluginBackups/`. Chuyển lại vào `Plugins` để khôi phục.
