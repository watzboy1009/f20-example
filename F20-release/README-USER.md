# F20 Tools Installer

Works over the ENET cable with BMW iDrive 6 (NBT Evo). Version 1.0.1.11 has seven steps:

| Step | What it does |
| --- | --- |
| 1. Connect | Finds the car and opens SSH (you confirm the head unit's fingerprint). |
| 2. iDriveDeck add-ons | Adds the **F20 Tools page** and/or **Hello BMW** to iDriveDeck's **iDrive Appearance** app. Changes the car. |
| 3. Car picture finder | Read only. |
| 4. CarPlay checker | Read only. |
| 5. Headunit reader | Read only. Reads module coding over ENET (no SSH needed). |
| 6. My Vehicle picture preview | On this computer only. Tries a car picture you made on a simulated My Vehicle tile. No car needed. |
| 7. Background reader | Read only. Copies the iDrive background scene files to this computer. |

The F20 Tools plugin itself is not installed by this version (it needs a QNX build). Restart iDrive and Hello BMW
now live in iDrive Appearance, so they need no QNX build.

## Before you start
1. Park the car, switch iDrive on, connect the computer to the car with the ENET cable.
2. Open **Bavarian SSH Client**, choose **Enable SSH** and wait until it says SSH is on.
   Temporary SSH ends when iDrive restarts.

## Connect (step 1)
1. Unzip. Windows: open `x64\F20ToolsInstaller.exe` (Intel/AMD PCs) or `arm64\...` (Windows on ARM).
   macOS: open `F20ToolsInstaller-Intel` (Intel Mac) or `F20ToolsInstaller-AppleSilicon` (M1 and later).
2. The installer page opens in your browser. Press **Find car automatically** (or type the head unit IP),
   enter the SSH password and press **Connect**.
3. Compare the **fingerprint** with the one from the last time you connected to this car, then tick the box.

## iDriveDeck add-ons (step 2)
Needs iDriveDeck's **iDrive Appearance** app on the car.

| Add-on | What it does |
| --- | --- |
| **Hello BMW** | A **Hello BMW** button next to Restart iDrive in My Vehicle > iDrive Appearance. It opens a "Hello BMW" page with a Close button. |
| **F20 Tools page** | A **F20 Tools** button (in the free slot next to Restart iDrive) opens the F20 Tools page: Hello BMW (when ticked), Snow, Rain, "Car picture: coming later" and Back. With this page, the Hello BMW button moves onto it. |
| ~~Restart iDrive asks first~~ | Removed in v1.0.1.7: iDrive Appearance already has its own **Restart iDrive** button. If an older version put it on the car, Check says so and Apply takes it out. |

1. Press **Check (read only)**. The boxes show what is on the car now. A box that cannot be used on this car is greyed out,
   with the reason below.
2. Tick what you want, untick what you want removed. Untick everything to put the original iDrive Appearance back.
3. Tick "The car is parked...", press **Apply**. Write down the backup paths it shows.
4. Hold the volume knob until iDrive restarts. My Vehicle → iDrive Appearance.

Apply always starts from iDrive Appearance's original files and adds what is ticked. Only `DeckAppearance.xml`
and, for Hello BMW / the F20 Tools page, `DeckAppearance_ALL_Images.zip` change. The originals are saved in
`Downloads/F20Tools-backups/<time>/DeckAppearance/` and on the car in `/var/opt/hmi/data/ID5/PluginBackups/F20-addons-<time>/`.
Reinstalling or updating iDriveDeck removes the add-ons: run step 2 again. Hello BMW added by version 1.0.1.4 is
recognised; its backup (`F20-hello-<time>`) is used and kept.

## Car picture finder (read only)
Step 3 of the page looks for the file that holds the car picture in My Vehicle. Tick **Car picture finder**, press
**Run car picture finder**. It only runs `uname -a`, `cat /opt/sys/etc/nbt_version.txt`,
`find /fs/sda0/opt/hmi/ID5/data/ro -type f` and `cat` on image files whose path mentions the car, and saves
`F20Tools-car-picture-scan-<date>.zip` in your Downloads folder. Nothing on the car is changed. The zip holds BMW's
own pictures: keep it private, do not share or commit it.

## CarPlay checker (read only)
Step 4 shows how CarPlay, Wi-Fi and Bluetooth are set up on the head unit. Tick **CarPlay checker**, press
**Run CarPlay checker**. It only runs `uname -a`, `cat /opt/sys/etc/nbt_version.txt`,
`cat /var/opt/conn/carplay/carplay.ini`, two `test -d` for CarPlay add-ons, `pidin -f a`, `ifconfig -a` and a `find`
for FSC file names (their contents are never read), and saves `F20Tools-carplay-check-<date>.txt` in Downloads.
Nothing on the car is changed. The report lists program names and interface names only (no addresses).

## Headunit reader (read only)
Step 5 reads the coding of the car's modules over the ENET cable, through the car's gateway (port 6801). It needs
no SSH. **Find car automatically** fills in the gateway IP (or type it in step 1). Close BimmerCode, E-Sys and other
diagnostic apps first, and keep the ignition on.

- **Find modules** asks every module address 00-7F for `22 F150` and `22 F101`, and lists the modules that answer with
  their CAFD (coding data file) names. About 1-2 minutes. Saves `F20Tools-headunit-reader-modules-<date>.txt` in Downloads.
- **Read coding** reads one module's `22 F101` (software and CAFD list), `22 37FE` (coding stamp) and its coding
  blocks, and shows them as raw hex. Head unit (63): `3000`-`3010` (NBT Evo coding + its signature), a few seconds.
  Other modules: `3000`-`3FFF`, a few minutes. Saves `F20Tools-headunit-reader-<address>-<date>.txt` in Downloads.
- **Named settings**: BMW does not publish which byte holds which setting, and the positions change with each CAFD
  id and version. When a catalog for the module's CAFD is known, its settings are shown by name next to the raw bytes.
  Built in: evocode's starter catalog (CAFD `00001EF6` 006.031.014: A4A, CarPlay full-screen, CarPlay enable).
  Add more as `cafd_<id>.json` (evocode's catalog format) in `Downloads/F20Tools-catalogs`. A catalog made for another
  version of the same CAFD is used with a warning.
- Head unit blocks carry BimmerCode's expert-mode names (3000 HMI, 3001 EXBOX, 3002 AUDIO_TUNER_TRAFFIC,
  3003 TELEFON_TELEMATIK_ONLINE, 3004 SYSTEM_EINSTELLUNGEN, 3005 APIX_CID; 3010 is the coding signature).
- **Changes since the last read**: each read is also kept as a `.json` next to the report. The next read of the same
  module lists every byte that changed (block, byte, old -> new, which bits). To find where a setting lives: read,
  change that one setting with BimmerCode or E-Sys, read again.

Every request is UDS service `22` (ReadDataByIdentifier). The program refuses any other request before it is sent:
it never writes coding (`2E`), never changes the diagnostic session (`10`), never asks for security access (`27`),
never runs a routine (`31`), never clears fault memory (`14`) and never resets a module (`11`). The values are shown
raw: what each byte means is defined by the module's CAFD, which this program does not have.

## Background reader (read only)

The iDrive background is a 3D scene (sky, floor, glow and line textures, meshes, shaders), not one picture. This step copies those
files from the car to this computer so you can see what they are. It changes nothing on the car.

- It only runs `uname -a`, `cat /opt/sys/etc/nbt_version.txt`, `test -d`, `find ... -type f` and `cat`, in `widgetasset/background`
  (BMW and BMW M themes) and `widgetasset/backgroundAZList`.
- Files go to `Downloads\BMW\F20-car-files\background-<time>\` with the same folder layout as on the car.
- `background-report.txt` lists every file with its size and sha256, the size of every PNG, the colour names in `scene.pbx` and how the
  BMW files differ from the BMW M files. `background-preview.png` shows all the PNGs side by side on a checkerboard, in the order of the report.
- Files over 5 MB, and anything beyond 20 MB in total, are skipped and noted in the report.

## My Vehicle picture preview (on this computer only)
Step 6 helps you check a car picture you made for My Vehicle (`nbt-hero.png`) before you put it in the car.
It needs no car and no connection, and nothing is sent to the car: the picture is only read on this computer.

1. Tick **My Vehicle picture preview**, then choose your picture under **Picture to try**.
2. The picture is drawn on a simulated My Vehicle tile (red title, the two lines of trip data, grey background).
   Optional: choose a second picture under **Compare with** (for example the factory `id6hero_f20.png` from your
   backup) to see both tiles side by side.
3. **Guide lines** shows the 378x243 picture frame (blue), the car with its shadow (yellow), where the solid car
   body ends (orange) and the bottom of the "18.2 km/h" line (pink). **Zoom** 1x / 2x / 3x (3x shows pixels).
4. Below the tile: the PNG check (378x243, RGBA 8-bit, only IHDR/IDAT/IEND like the factory picture) and the
   measurements: car size (% of the frame and of the factory car), free space under the car body, how far the shadow
   reaches, free space above and on each side, how far the car is from the centre, and the space to the "18.2 km/h" line.
   Problems (wrong size or colour, empty picture, not a PNG) mean the picture should not go in the car.
   Warnings (extra PNG data, car touching the edge, car far off centre, car closer than 40 px to the text) are worth a look.

The tile background is a simulation taken from a photo of the screen: sizes and positions are right, colours are close
but not exact, and the text line position is approximate.

## Try it without a car
Start the installer with `--simulate` (Windows: double-click `Try-without-car.bat`; macOS: run
`./F20ToolsInstaller-Intel --simulate` or `./F20ToolsInstaller-AppleSilicon --simulate` in Terminal).
A yellow SIMULATION bar is shown, a pretend car with iDrive Appearance is kept in memory, and nothing is sent to a
real car. After each Apply, the "SIMULATED CAR" line shows which buttons iDrive Appearance would show.
