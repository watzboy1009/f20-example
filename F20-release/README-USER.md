# F20 Tools Installer

Installs F20 Tools (BMW iDrive 6 / NBT Evo) over the ENET cable. After installing, F20 Tools appears in
**My Vehicle**. You choose which features to install:

| Feature | What it does |
| --- | --- |
| **Restart iDrive** | Restarts iDrive. Asks first: press it twice within 5 seconds. |
| **Hello BMW** | Opens a full-screen "Hello BMW" page with a Close button. |

## Before you start
1. Park the car, switch iDrive on, connect the computer to the car with the ENET cable.
2. Open **Bavarian SSH Client**, choose **Enable SSH** and wait until it says SSH is on.
   Temporary SSH ends when iDrive restarts.

## Install
1. Unzip. Windows: open `x64\F20ToolsInstaller.exe` (Intel/AMD PCs) or `arm64\...` (Windows on ARM).
   macOS: open `F20ToolsInstaller-Intel` (Intel Mac) or `F20ToolsInstaller-AppleSilicon` (M1 and later).
2. The installer page opens in your browser. Press **Find car automatically** (or type the head unit IP),
   enter the SSH password and press **Connect**.
3. Compare the **fingerprint** with the one from the last time you connected to this car, then tick the box.
4. Press **Check compatibility**. Only go on when it says "Ready to install".
5. Under step 3, **tick the features you want**: Restart iDrive, Hello BMW, or both. Unticked features are
   not installed. If F20 Tools is already on the car, the boxes start with what is installed now.
6. Tick "The car is parked...", press **Install selected**. Write down the backup path if one is shown.
7. Hold the volume knob until the screen goes dark. When iDrive is back: My Vehicle → **F20 Tools**.

## Uninstall
- **Remove one feature:** do steps 1–4, untick that feature (keep the other ticked), press **Install selected**.
- **Remove everything:** do steps 1–4, tick "The car is parked...", press **Uninstall all of F20 Tools**.

Then hold the volume knob to restart iDrive. Removed versions are kept in
`/var/opt/hmi/data/ID5/PluginBackups/`; move a folder back into `Plugins` to restore it.

## Car picture finder (read only)
Step 4 of the page looks for the file that holds the car picture in My Vehicle. Tick **Car picture finder**, press
**Run car picture finder**. It only runs `uname -a`, `cat /opt/sys/etc/nbt_version.txt`,
`find /fs/sda0/opt/hmi/ID5/data/ro -type f` and `cat` on image files whose path mentions the car, and saves
`F20Tools-car-picture-scan-<date>.zip` in your Downloads folder. Nothing on the car is changed. The zip holds BMW's
own pictures: keep it private, do not share or commit it.

## CarPlay checker (read only)
Step 5 shows how CarPlay, Wi-Fi and Bluetooth are set up on the head unit. Tick **CarPlay checker**, press
**Run CarPlay checker**. It only runs `uname -a`, `cat /opt/sys/etc/nbt_version.txt`,
`cat /var/opt/conn/carplay/carplay.ini`, two `test -d` for CarPlay add-ons, `pidin -f a`, `ifconfig -a` and a `find`
for FSC file names (their contents are never read), and saves `F20Tools-carplay-check-<date>.txt` in Downloads.
Nothing on the car is changed. The report lists program names and interface names only (no addresses).

## Try it without a car
Start the installer with `--simulate` (Windows: double-click `Try-without-car.bat`; macOS: run
`./F20ToolsInstaller-Intel --simulate` or `./F20ToolsInstaller-AppleSilicon --simulate` in Terminal).
A yellow SIMULATION bar is shown, a pretend car is kept in memory, and nothing is sent to a real car.
