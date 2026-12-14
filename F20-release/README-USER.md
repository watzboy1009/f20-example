# F20 Tools Installer

Works over the ENET cable with BMW iDrive 6 (NBT Evo). Version 1.0.1.5 has four steps:

| Step | What it does |
| --- | --- |
| 1. Connect | Finds the car and opens SSH (you confirm the head unit's fingerprint). |
| 2. iDriveDeck add-ons | Adds **Hello BMW** and/or **Restart iDrive asks first** to iDriveDeck's **iDrive Appearance** app. Changes the car. |
| 3. Car picture finder | Read only. |
| 4. CarPlay checker | Read only. |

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
| **Restart iDrive asks first** | iDrive Appearance's own **Restart iDrive** button no longer restarts at once: it opens a "Restart iDrive?" page. **Cancel** goes back; **Restart now** restarts iDrive. |

1. Press **Check (read only)**. The boxes show what is on the car now. A box that cannot be used on this car is greyed out,
   with the reason below.
2. Tick what you want, untick what you want removed. Untick everything to put the original iDrive Appearance back.
3. Tick "The car is parked...", press **Apply**. Write down the backup paths it shows.
4. Hold the volume knob until iDrive restarts. My Vehicle → iDrive Appearance.

Apply always starts from iDrive Appearance's original files and adds what is ticked. Only `DeckAppearance.xml`
and, for Hello BMW, `DeckAppearance_ALL_Images.zip` change. The originals are saved in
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

## Try it without a car
Start the installer with `--simulate` (Windows: double-click `Try-without-car.bat`; macOS: run
`./F20ToolsInstaller-Intel --simulate` or `./F20ToolsInstaller-AppleSilicon --simulate` in Terminal).
A yellow SIMULATION bar is shown, a pretend car with iDrive Appearance is kept in memory, and nothing is sent to a
real car. After each Apply, the "SIMULATED CAR" line shows which buttons iDrive Appearance would show.
