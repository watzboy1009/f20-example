# Add-on platform plan (giai đoạn 1, không cần QNX): đề xuất, chưa làm

Mục tiêu: biến bước "iDriveDeck add-ons" của bộ cài thành **nền tảng add-on**. Mỗi add-on là một **gói dữ liệu**
(XML + ảnh + mô tả), không phải code Go. Thêm add-on mới = thêm một thư mục, không sửa `addons.go`.
Không cần QNX SDP 6.5: không đụng `.so`, manifest hay worker của app nào.

Nguồn đã đọc (chỉ đọc): `F20-release/addons.go`, `addons_test.go`, `simcar.go`, `simhost/DeckAppearance.xml`,
`references/iDriveDeck/source/native/src/plugins/deck_appearance.cpp`.

## Giới hạn (nói rõ trước)
- Add-on chỉ thêm / sửa **giao diện** trong app chủ: trang (`hmiState`), nút, chữ, ảnh, chuyển trang (`hmiAction`).
- Nút chỉ được gọi **raAction mà code của app chủ đã xử lý**. raAction mới không có code nào chạy.
- Không có: logic mới, hẹn giờ, đọc xe, ghi ECU, hiệu ứng mới, đổi ảnh xe. Những thứ đó cần giai đoạn 2 (QNX).
- Cài lại / cập nhật app chủ (iDriveDeck) xoá add-on. Chạy lại Apply.

## Hiện trạng (v1.0.1.5)
- 2 add-on viết cứng trong Go: `helloAddon`, `restartAddon` (`addons.go`), danh sách `addons = []addon{...}`.
- App chủ cố định: `DeckAppearance` (iDrive Appearance, connector 243).
- `mergeXML` chèn text vào đúng 4 chỗ: trước `</actions>`, `</models>`, `</components>` của trang 100, `</hmiStates>`;
  cộng 1 kiểu sửa tại chỗ (`retargetFrom` → `retargetTo`). Nhận ra add-on bằng `signature`.
- Đã có sẵn và **giữ nguyên**: Check chỉ đọc, Apply luôn dựng lại từ file gốc, backup trên xe
  (`PluginBackups/F20-addons-<giờ>/` + `f20-addons.json`) và trên máy (`Downloads/F20Tools-backups/`), upload tên tạm →
  đọc lại → đổi tên, lỗi thì trả file cũ, khoá riêng từng add-on không hợp, 20+ test trong `addons_test.go`.

Giai đoạn 1 chỉ đổi **nơi định nghĩa add-on** (Go → gói dữ liệu) và thêm kiểm tra. Cơ chế cài giữ như cũ.

## Định dạng gói add-on

```
F20-release/addons/
├── hello/
│   ├── addon.json
│   ├── actions.xml      (tuỳ chọn) chèn trước </actions>
│   ├── models.xml       (tuỳ chọn) chèn trước </models>
│   ├── page100.xml      (tuỳ chọn) chèn trước </components> của trang 100
│   ├── states.xml       (tuỳ chọn) chèn trước </hmiStates>
│   ├── accent.xml       (tuỳ chọn) dòng vạch accent, chỉ chèn khi app chủ có model 65300
│   └── images/59101.png, 59120.png
└── restart/
    └── ...
```

`addon.json` (ví dụ Restart iDrive):

```json
{
  "format": 1,
  "key": "restart",
  "name": "Restart iDrive asks first",
  "version": "1.0",
  "host": { "app": "DeckAppearance", "connector": 243, "tested": ["iDriveDeck 0.7.20"] },
  "signature": "<button id=\"450\" action=\"145\" text=\"Restart iDrive\">",
  "ids": { "actions": [145, 146], "states": [141], "components": [530, 531, 532, 533, 65305] },
  "images": [],
  "retarget": [{ "from": "<button id=\"450\" action=\"47\" text=\"Restart iDrive\">",
                 "to":   "<button id=\"450\" action=\"145\" text=\"Restart iDrive\">" }],
  "needs": {
    "raActions": [47],
    "models": [50],
    "exactlyOnce": ["<button id=\"450\" action=\"47\" text=\"Restart iDrive\">"],
    "freeRects": []
  },
  "order": 20
}
```

- `order`: vị trí cố định khi ghép, để mọi lần Apply cho ra **cùng byte** (như `TestApplyBothAnyOrderSameBytes`).
- `needs.freeRects`: ô trống trên trang 100 mà add-on cần (Hello BMW: `[360, 241, 320, 54]`).
- Không dùng chú thích XML làm dấu (giữ quy tắc cũ: chưa biết parser của xe có nhận không).
- Gói được nhúng vào bộ cài bằng `go:embed addons/*`, vẫn chỉ 1 file `.exe`.

## Kiểm tra mỗi gói (bộ cài từ chối cả gói nếu sai)
1. `addon.json` đúng `format`, `key` chỉ chữ thường / số / `-`, không trùng gói khác.
2. Mỗi đoạn XML parse được khi bọc vào thẻ cha tương ứng; **chỉ** các thẻ: `hmiAction`, `imageIdModel`, `hmiState`,
   `components`, `button`, `label`, `image`, `properties` và con của chúng (như trong XML hiện có).
3. Mọi `id` trong XML phải nằm trong `ids` đã khai, và ngược lại.
4. `ids` không trùng **giữa các gói** (kiểm tra lúc build + test), và phải trống trong file gốc của app chủ trên xe.
5. Nút có `action` là raAction thì raAction đó phải có trong `needs.raActions` **và** trong **danh mục action đã
   xác minh** (mục dưới). Không cho gói khai raAction mới.
6. Ảnh: PNG, đúng tên `<id>.png`, id có trong `images`, chưa có trong zip ảnh của app chủ, mỗi ảnh ≤ 1 MB.
7. Mọi `rect` nằm trong khung 700 px (`paneWidth`), không đè nút có sẵn trên trang 100.
8. `signature` xuất hiện đúng 1 lần trong XML sau khi ghép, 0 lần trong file gốc.

## Danh mục action của app chủ
File `F20-release/addons/hosts/DeckAppearance.json`: raAction nào có code xử lý, làm gì, đã thử trên xe chưa.
Đọc từ `deck_appearance.cpp` (iDriveDeck 0.7.20, `onInit`):

| raAction | Việc | Rủi ro |
| --- | --- | --- |
| 20 | Snow bật/tắt (`deck-snow-qnx`) | thấp |
| 26 | Rain bật/tắt | thấp |
| 46 | Trả màu accent gốc của BMW | trung bình (ghi file hệ thống, có thử việc) |
| 47 | Restart iDrive ngay (`deck-accent-qnx --restart`) | cao: chỉ gọi từ trang hỏi trước |
| 76 | Màu accent mặc định cho app | thấp |
| các preset màu (`addPreset<0..19>`) | Chọn 1 trong 20 màu | trung bình, cần map id ↔ màu trước khi cho dùng |

Gói chỉ được dùng action có `"verified": true`. Action rủi ro cao (47) bắt buộc phải nằm sau trang hỏi.

## Thay đổi trong bộ cài
- `addons.go`: thay `helloAddon` / `restartAddon` bằng bộ nạp gói (`loadAddons(fs.FS)`), giữ nguyên `mergeXML`,
  `stripXML`, `rezip`, backup, `swapHostFiles`. `needs` viết cứng → kiểm tra chung từ `addon.json`.
- Trang bộ cài (`index.html`): danh sách ô tick sinh từ gói (tên, phiên bản, lý do bị khoá). Giữ nút Check / Apply và
  ô "xe đã đỗ".
- `f20-addons.json` trên xe: thêm `version` của từng gói. Đọc được bản cũ (v1.0.1.4, v1.0.1.5).
- Thêm `F20-release/addons/README.md`: cách viết một gói, kèm gói mẫu.

## Các bước (mỗi bước xong khi test pass)
1. **Chuyển Hello BMW + Restart sang gói, không đổi kết quả.** Test vàng: XML + zip sau Apply phải **giống từng byte**
   bản v1.0.1.5 với mọi tổ hợp tick. Toàn bộ `addons_test.go` cũ vẫn pass.
2. **Kiểm tra gói** (8 mục trên), mỗi mục 1 test âm (gói hỏng bị từ chối, xe không bị đụng tới).
3. **Danh mục action** `DeckAppearance.json` + test: gói dùng action chưa xác minh bị từ chối.
4. **Giao diện bộ cài** sinh từ gói; simulator (`simcar.go`, `Try-without-car.bat`) hiển thị trang mới của từng gói.
5. **Gói mẫu thứ 3** chỉ dùng action rủi ro thấp (ví dụ trang "Weather" gom Snow / Rain), để chứng minh thêm
   add-on không cần sửa Go. Chạy thử đầy đủ trên simulator.
6. Cập nhật README, CHANGELOG, `F20-release/README-USER.md`. Bump phiên bản **chỉ khi Tobi duyệt** phát hành.

## Chưa làm trong giai đoạn 1
- Nạp gói từ thư mục ngoài `.exe` (gói của người khác): để sau, cần thêm cảnh báo và chữ ký.
- App chủ khác ngoài iDrive Appearance (ví dụ MTools của Custom-ID6-Apps, connector 247): định dạng `host` đã chừa
  chỗ, nhưng mỗi app chủ cần danh mục action riêng và test riêng.
- Giai đoạn 2 (cần QNX): 1 plugin host chung của F20 đọc cấu hình trang / nút và chạy script trên xe.

## Cần xác nhận trên xe (chưa thử)
- Hello BMW và Restart hỏi trước chạy đúng (đang chờ từ v1.0.1.5).
- `hmiAction` có nhảy được sang trang của app khác / màn hình gốc BMW không (quyết định add-on có thể làm "lối tắt").
- XML trên xe của các bản iDriveDeck khác 0.7.20 có cùng cấu trúc trang 100 không.
