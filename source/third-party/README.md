| File trong F20 Tools | Nguồn iDriveDeck | Cách dùng |
| --- | --- | --- |
| native/sdk/bmw_list.h | source/native/sdk/bmw_list.h | chép nguyên |
| native/tests/fake_bmw.cpp, .h | source/native/tests/ | chép nguyên |
| native/src/effects/snow.c, weather.h | source/native/src/appearance/ | chép nguyên |
| native/src/common/plugin_factory.h | source/native/src/common/plugin_factory.h | chuyển thể |
| native/src/common/f20_spawn.h | source/native/src/appearance/mtools_spawn.h | chuyển thể |

Giấy phép: [iDriveDeck-LICENSE](iDriveDeck-LICENSE) (MIT, Copyright (c) 2026 ID6 Apps contributors).

`F20-release/simhost/`: file `DeckAppearance.manifest`, `DeckAppearance.xml`, `DeckAppearance_ALL_Images.zip` chép nguyên
từ gói iDriveDeck v0.7.20 (`packages/appearance.zip`, MIT). Chỉ dùng làm app "iDrive Appearance" của xe giả (`--simulate`, test).
Bố cục trang 100 và danh sách ID của app này được đọc từ `source/native/src/plugins/deck_appearance.cpp` để tránh trùng.
Add-on Restart iDrive (v1.0.1.5) không chép mã: nó chỉ dùng lại raAction 47 sẵn có của iDrive Appearance
(`deck-accent-qnx --restart`). `f20_restart.c` (viết lại theo accent_tool.c) đã bỏ, còn trong tag v1.0.1.3.

## evocode (Apache-2.0, Copyright 2026 Igor Titov) — từ v1.0.1.8
- `F20-release/catalogs/cafd_00001EF6.json`: chép nguyên catalog khởi đầu của evocode (5 tham số, CAFD 00001EF6 006.031.014).
- Bố cục SVK (các mục 8 byte nằm cuối), datagroup coding NBT Evo `3000-300F` + chữ ký `3010`, định dạng catalog: theo
  `evocode/uds.py`, `coding.py`, `catalog.py`, viết lại bằng Go (`coding.go`, `catalog.go`). Không dùng phần ghi / ký / giải mã CAFD.
- Giấy phép: [evocode-LICENSE](evocode-LICENSE); NOTICE đi kèm bộ cài trong `F20-release/Licenses/evocode-NOTICE`.
