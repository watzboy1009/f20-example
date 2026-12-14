# Quick Start

**Hello BMW + Restart iDrive (hỏi trước), không cần QNX (v1.0.1.5):**
1. Xe cần có iDriveDeck với app **iDrive Appearance**.
2. Thử trên máy tính trước: trong zip Windows bấm `Try-without-car.bat` (xe giả, không gửi gì ra xe).
3. Ở xe (đỗ, iDrive bật, cáp ENET, SSH tạm thời): mở bộ cài, Connect, xác nhận fingerprint, bước 2
   **iDriveDeck add-ons** → Check → tick → "car is parked" → Apply. Giữ núm âm lượng để khởi động lại iDrive.
4. My Vehicle → iDrive Appearance → Hello BMW / Restart iDrive (hỏi "Restart iDrive?" trước).
   Bỏ hết tick + Apply = trả iDrive Appearance gốc.

**Plugin F20 Tools (effects, Car picture placeholder):** test trên máy tính `cd source/native && make -f host-test.mk test`
(phải thấy `all passed` 2 lần và `XML OK`). Build cho xe cần QNX SDP 6.5 (`sh source/native/build.sh`); bộ cài chưa cài plugin này.
