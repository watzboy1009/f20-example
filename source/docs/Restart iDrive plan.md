# Restart iDrive plan: quy trình từng bước cho F20 Tools v0.1

Ký hiệu: 💻 làm trên máy tính, 🚗 làm với xe (xe đỗ, iDrive bật, nối cáp ENET). ✅ = cách biết bước đã xong.

## Phần 1. Máy tính

**Bước 1. 💻 Chuẩn bị môi trường test**
Cài WSL Ubuntu trên Windows, rồi: `sudo apt install g++ make python3-pip && pip install Pillow`.

**Bước 2. 💻 Chạy test**
`cd F20Tools-main/source/native && make -f host-test.mk test`
✅ `24 cases, 0 failed checks`, layout `0 failed`, `all passed` hai lần và `XML OK`.
Muốn tự bấm thử: `make -f host-test.mk sim && ./build/restart-sim` (xem `source/native/simulator/README.md`).

**Bước 3. 💻 Xem / chỉnh giao diện** (tuỳ chọn)
`cd F20Tools-main/source && python3 tools/make_f20tools.py --preview ../images/thu.png`
✅ Ảnh mô phỏng mở được, đúng ý bạn.

**Bước 4. 💻 Bộ công cụ QNX SDP 6.5 + ARM GCC 4.4.2**
Phần mềm thương mại, phải có bản quyền hợp lệ (myQNX / QNX Download Center / QNX licensing). Chạy trên Linux x86.
✅ `qcc -V` chạy được và có `gcc_ntoarmv7le`.

## Phần 2. Đọc thông tin xe (chỉ đọc, không thay đổi gì)

**Bước 5. 🚗 Kết nối và ghi lại thông tin**
SSH vào đầu iDrive như lúc cài iDriveDeck, chạy:
```
cat /opt/sys/etc/nbt_version.txt
uname -a
/opt/sys/bin/LayerManagerControl get screen 0
ls /var/opt/hmi/data/ID5/Plugins
grep -h "<id>" /var/opt/hmi/data/ID5/Plugins/*/*.manifest
df -k /var/opt/hmi/data/ID5
```
✅ Có: mã firmware, độ phân giải màn (giao diện hiện làm cho 1280×480), danh sách Plugins, **connector 141 chưa ai dùng**,
còn chỗ trống. Nếu `uname -a` báo `hu-jacinto` thì dừng lại hỏi: máy kiểu tách 2 bộ xử lý cần đường dẫn khác.

**Bước 6. 🚗→💻 Lấy 2 file framework về máy build**
Chép `/opt/hmi/ID5/lib/libAppFramework.A.so` và `libCoreFramework.A.so` (chế độ nhị phân) vào
`source/native/frameworks/`. So SHA-256 với bảng trong `AgentReadMe.md` của iDriveDeck.
✅ Hash khớp bảng iDriveDeck → plugin dựng theo SDK này nhiều khả năng tương thích.

## Phần 3. Build

**Bước 7. 💻 Build v0.1**
`sh source/native/build.sh`
✅ Có `source/native/out/F20Tools/` gồm `F20Tools`, `f20-restart-qnx`, `F20Tools.manifest`, `F20Tools.xml`,
`F20Tools_ALL_Images.zip`, và `out/F20Tools.sha256`. Script không cài gì.

## Phần 4. Cài và thử trên xe (mỗi bước cần bạn đồng ý)

**Bước 8. 🚗 Cài** theo [AgentReadMe.md](../../AgentReadMe.md#cài-đặt): tải lên thư mục tạm, kiểm tra lại từng file,
rồi mới chuyển vào Plugins. Giữ núm âm lượng để khởi động lại iDrive.
✅ My Vehicle có mục **F20 Tools**, mở ra thấy ô Restart iDrive "asks first".

**Bước 9. 🚗 Thử nút**
- Bấm 1 lần → "Press again to restart". Chờ 5 giây → về "asks first". ✅ Không khởi động lại.
- Bấm 2 lần liền → "Restarting iDrive..." → màn tắt và iDrive khởi động lại. ✅ Sau khi lên lại, F20 Tools vẫn còn.
- Nếu hiện "iDrive did not restart": đọc `/dev/shmem/f20-tools.log` qua SSH (trước khi tắt xe) và gửi lại.

**Bước 10. 🚗 Nếu có vấn đề: gỡ** theo [AgentReadMe.md](../../AgentReadMe.md#gỡ-cài-đặt).

## Phần 5. Tiếp theo
- v0.2: `build.sh --effects` + `make_f20tools.py --with-effects` → Snow / Rain / Meteor shower. Lặp lại bước 7–9.
- v0.3: Car picture (cần thiết kế an toàn: sao lưu ảnh gốc, tự khôi phục nếu iDrive không khởi động được).
