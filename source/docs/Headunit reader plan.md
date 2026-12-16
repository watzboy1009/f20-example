# Headunit reader (v1.0.1.8): đọc coding module qua ENET, chỉ đọc

## Mục tiêu
Xem coding hiện tại của các module (HU NBT Evo, FEM, KOMBI...) giống E-Sys / BimmerCode, nhưng **không bao giờ ghi**.
SSH cổng 22 không làm được việc này: coding đi qua gateway của xe bằng HSFZ (TCP 6801) + UDS.

## Cách làm
1. Bộ cài bước 1: **Find car** gửi UDP 6811 (như iDriveDeck), máy nào trả `DIAGADR10` là gateway → điền ô Gateway IP.
2. Bước 5, **Find modules**: một kết nối TCP tới gateway:6801, với mỗi địa chỉ 00-7F gửi `22 F150`
   (giống MStrobe scan của Custom-ID6-Apps). Module trả lời → đọc thêm `22 F101` (SVK), giải mã ra tên
   HWEL / BTLD / SWFL / **CAFD_xxxxxxxx_mmm_sss_ppp**.
3. **Read coding** một module: `22 F101`, `22 37FE` (dấu coding), rồi các khối coding. HU (63): `3000-3010`
   (NBT Evo: datagroup 3000-300F + chữ ký 3010, theo evocode). Module khác: `3000-3FFF`. Khối nào trả lời thì
   hiện hex thô; NRC 31 (không có) chỉ đếm. 8 DID liên tiếp không trả lời → dừng.
3b. **Tên tham số** (`catalog.go`): catalog JSON theo CAFD (định dạng evocode: datagroup, byte, mask, shift, values).
   Có sẵn catalog khởi đầu của evocode (CAFD 00001EF6 006.031.014, 5 tham số). Thêm `cafd_<id>.json` vào
   Downloads/F20Tools-catalogs. Sai phiên bản CAFD → vẫn hiện nhưng có cảnh báo.
4. Lưu báo cáo .txt trong Downloads.

## An toàn
- `readOnlyUDS` chặn mọi request không phải `22 <DID 2 byte>` trước khi gửi. Không 10 (session), 27, 2E, 2F, 31, 14, 11.
- Không đọc VIN (F190). Không cần SSH.
- Không ý nghĩa từng byte: cần file CAFD (của BMW, không có trong dự án). Chỉ hiện hex + tên CAFD.

## Khung HSFZ
`[len 4 byte][control 2 byte][F4][địa chỉ module][UDS]`. Control 0001 = dữ liệu, 0002 = gateway nhắc lại request,
0012 = alive check (trả 0013), 0040-0045 = gateway từ chối địa chỉ. `7F 22 78` = đang xử lý, chờ tiếp.
Theo iDriveDeck `diag_link.c`, `trio-collector/enet.go` (MIT).

## Chưa biết, cần thử trên xe
- HU có trả coding `3000-3FFF` ở phiên mặc định không (nếu chỉ trả NRC 7F / 33 thì cần phiên khác: không làm).
- Gateway F20 trả lời địa chỉ không có module bằng control 0041 hay im lặng (im lặng → Find modules lâu hơn, ~1,5 phút).
- Bố cục SVK của NBT Evo (bộ giải mã dò độ dài header; không khớp thì hiện hex thô).
- Head unit đang báo BCE-009 trong BimmerCode: xem Find modules có thấy địa chỉ 63 không.

## Nguồn đã tham khảo về coding HU (2026-12-15)
- BimmerCode, danh sách tuỳ chọn F20 (https://bimmercode.app/cars/f20): tên các mục Headunit (Max volume at startup,
  Warning chime, Ringtone, Start animation, Volume popup, Video in motion, CarPlay fullscreen...). Không có vị trí byte.
- evocode (https://github.com/FreZZZeR/evocode, Apache-2.0): đọc coding NBT Evo qua HSFZ ở phiên mặc định (`22 3000..3010`),
  bố cục SVK, catalog tên tham số. Vị trí byte chỉ công khai cho vài tham số của CAFD 00001EF6; còn lại phải lấy từ file
  CAFD của BMW (mã hoá, không dùng trong dự án).
- Cheat sheet E-Sys (vd. https://www.fclubmedia.com/2021/11/BMW-VIM-NBT.html): tên FDL (SPEEDLOCK_X_KMH_MIN...) trong
  khối 3000, không có byte.
- Muốn có tên cho mục BimmerCode trên xe Tobi: cần catalog đúng CAFD của xe (đọc bằng Find modules). Cách an toàn:
  so sánh 2 lần đọc trước/sau khi đổi 1 mục bằng BimmerCode/E-Sys (việc ghi do Tobi tự làm, F20 Tools không ghi).

## Xe của Tobi theo BimmerCode (ảnh chụp 2026-12-15), để đối chiếu khi đọc trên xe
Module HU_NBT. Khối (expert mode): 3000 HMI, 3001 EXBOX, 3002 AUDIO_TUNER_TRAFFIC, 3003 TELEFON_TELEMATIK_ONLINE,
3004 SYSTEM_EINSTELLUNGEN, 3005 APIX_CID.

| Nhóm | Mục | Giá trị hiện tại |
| --- | --- | --- |
| Acoustical confirmation | Checkbox acoustical lock confirmation | Not active |
| Audio | Maximum volume at startup | 25% |
| Audio | Warning chime | BMW warning chime |
| Audio | Ringtone | BMW ringtone |
| Audio | Bluetooth audio streaming | Unassigned value |
| Daytime running light | Checkbox daytime running light | Unassigned value |
| Display options | Start animation | M variant 1 |
| Display options | Volume popup | Active |
| Display options | Tire pressure control | Display temperature and pressure |
| Display options | Rear view camera zoom | Not active |
| Display options | Display full text messages | Unassigned value |
| Display options | Service history | Active |
| Display options | xView display | Not active |
| Doors/windows | Lock after pulling away | Active |
| Driving mode | SPORT driving mode configurable (1 of 2) | Active |
| Retrofit | HiFi loudspeaker system | Active |
| Sport displays | Sport displays / color | Active / Orange |
| Video | Video in motion | Unassigned value |
| Video | Video via USB | Active |
| Video | Additional video codecs and formats | Unassigned value |
| Warnings | Warning at startup | Not active |
| Warnings | Camera warning / Night vision warning | Unassigned value |

"Unassigned value" = byte trên xe không khớp giá trị nào BimmerCode biết. Vị trí byte của các mục này chưa biết:
tìm bằng "Changes since the last read" (đọc, Tobi đổi 1 mục, đọc lại), rồi ghi vào catalog `cafd_<id>.json`.

## Test
`go test ./...` trong F20-release: 10 test coding (`coding_test.go`), gateway giả `simgateway.go`.
Chạy thử: `F20ToolsInstaller --simulate` → bước 5 (module và coding là dữ liệu bịa).
