# Simulator

Từ v1.0.1.5, Restart iDrive và Hello BMW không còn trong plugin F20 Tools: chúng là add-on trong app
**iDrive Appearance** của iDriveDeck (bộ cài thêm vào, không cần QNX). Simulator Restart cũ (`restart_sim.cpp`)
đã bỏ cùng tính năng; bản cũ còn trong git tag v1.0.1.3.

## Thử add-on trên máy tính (không cần xe)

1. Bộ cài, xe giả trong bộ nhớ: trong zip Windows bấm `Try-without-car.bat`
   (hoặc `cd F20-release && go run . --simulate`). Bước 2 "iDriveDeck add-ons": Check, tick, Apply.
   Mỗi lần Apply, dòng `SIMULATED CAR` cho biết menu iDrive Appearance hiện nút gì.
2. Ảnh mô phỏng màn hình (trang 100, trang Hello BMW, trang "Restart iDrive?"):
   ```
   cd F20-release && F20_DEMO_OUT=/tmp/demo go test -run TestWriteAddonsDemo .
   cd .. && python3 source/tools/make_hello_host.py --preview /tmp/demo/DeckAppearance.xml /tmp/demo/DeckAppearance_ALL_Images.zip /tmp/demo/preview.png
   ```

## My Vehicle picture preview (bước 6, không cần xe)

Bước này không đụng tới xe, nên chạy giống nhau với xe thật hay `--simulate`: tick **My Vehicle picture preview**,
chọn `nbt-hero.png`, xem ô My Vehicle giả lập và số đo. Ảnh chụp lần chạy thử có ảnh xe thật (biển số) nên giữ riêng, không đưa vào git.

## Plugin F20 Tools (effects, Car picture)

`make -f host-test.mk test` trong `source/native` chạy mã plugin thật với iDrive giả.
