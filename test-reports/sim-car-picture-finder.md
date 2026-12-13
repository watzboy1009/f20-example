# Car picture finder: simulated run (2026-12-14)

```
Archive:  /root/F20Tools-car-picture-scan-SIMULATED-20261213-181556.zip
  Length      Date    Time    Name
---------  ---------- -----   ----
      270  1980-00-00 00:00   files-all.txt
       22  1980-00-00 00:00   pictures/bmw__id6l__vehicle__car_exterior_f20.png
       21  1980-00-00 00:00   pictures/bmw__id6l__vehicle__car_exterior_x5.png
      394  1980-00-00 00:00   candidates.txt
      467  1980-00-00 00:00   report.txt
---------                     -------
     1174                     5 files

F20 Tools car picture scan (read only), 2026-12-13 18:15:56
$ uname -a
QNX hu-omap 6.5.0
$ cat /opt/sys/etc/nbt_version.txt
NBTevo_N18032I
$ find '/fs/sda0/opt/hmi/ID5/data/ro' -type f
4 files, 2 candidate pictures (image files whose path mentions the car)
$ cat '/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l/vehicle/car_exterior_f20.png'
$ cat '/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l/vehicle/car_exterior_x5.png'
copied 2 pictures, 43 bytes. Nothing on the car was changed.

/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l/vehicle/car_exterior_f20.png	22 bytes	sha256 a150a366ba638d469ec7baac5a4919ef91e137f5b83d0f60b1ab35ee75546a0d	pictures/bmw__id6l__vehicle__car_exterior_f20.png
/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l/vehicle/car_exterior_x5.png	21 bytes	sha256 d6848e51a7c79f2988a116e2867410c0b6ea61cc777ab07773e9c6f392984065	pictures/bmw__id6l__vehicle__car_exterior_x5.png
```
