#!/bin/sh
# Build F20 Tools for the head unit and stage the plugin folder in out/F20Tools.
#   sh native/build.sh              v0.1: Restart iDrive only
#   sh native/build.sh --effects    adds Snow / Rain / Meteor shower
# Needs a legitimately licensed QNX SDP 6.5 (Linux x86 host) with ARM GCC 4.4.2, and the car's own
# libAppFramework.A.so + libCoreFramework.A.so in native/frameworks (never commit or share them).
# Installs nothing. Mirrors iDriveDeck source/native/build.sh (MIT).
set -eu
cd "$(dirname "$0")"
effects=0
[ "${1:-}" = "--effects" ] && effects=1
export QNX_HOST="${QNX_HOST:-/opt/qnx650/host/linux/x86}"
export QNX_TARGET="${QNX_TARGET:-/opt/qnx650/target/qnx6}"
export QNX_CONFIGURATION="${QNX_CONFIGURATION:-/etc/qnx}"
export PATH="$QNX_HOST/usr/bin:$PATH"
frameworks="${NBTEVO_FRAMEWORKS_DIR:-$PWD/frameworks}"
for lib in libAppFramework.A.so libCoreFramework.A.so; do
    test -f "$frameworks/$lib" || { echo "Missing private framework: $frameworks/$lib" >&2; exit 1; }
done
c() { qcc -V4.4.2,gcc_ntoarmv7le -Wc,-std=c99 -include stddef.h -mno-unaligned-access -Wall -Wextra -Werror "$@"; }
cxx() { qcc -V4.4.2,gcc_ntoarmv7le_gpp -lang-c++ -Wc,-std=gnu++98 -D_QNX_SOURCE -mno-unaligned-access -Wall -Wextra -Werror "$@"; }
mkdir -p out
flags=""
[ $effects = 1 ] && flags="-DF20_WITH_EFFECTS"

c -O2 src/workers/f20_restart.c -o out/f20-restart-qnx
[ $effects = 1 ] && c -O2 src/effects/snow.c -lm -lsocket -o out/f20-effects-qnx
cxx $flags -Isdk -Isrc/common -O2 -fno-exceptions -fPIC -shared src/plugins/f20_tools.cpp \
    "$frameworks/libAppFramework.A.so" "$frameworks/libCoreFramework.A.so" \
    -Wl,--allow-shlib-undefined -Wl,-soname,libF20Tools.so -o out/libF20Tools.so

# iDriveDeck lesson: unsigned division helpers are missing on the head unit, a plugin importing them won't load.
if arm-unknown-nto-qnx6.5.0eabi-nm -D -u out/libF20Tools.so | grep -Eq '__(u)?(div|mod)si3|__aeabi_uidiv'; then
    echo "libF20Tools.so imports a division helper the head unit lacks" >&2; exit 1
fi

# v1.0.1: one page per choice of features (Restart iDrive / Hello BMW) for the installer's tick boxes.
rm -rf out/variants
if [ $effects = 1 ]; then (cd .. && python3 tools/make_f20tools.py --with-effects); else (cd .. && python3 tools/make_f20tools.py --variants native/out/variants); fi
rm -rf out/F20Tools && mkdir -p out/F20Tools
cp out/libF20Tools.so out/F20Tools/F20Tools
cp out/f20-restart-qnx out/F20Tools/
[ $effects = 1 ] && cp out/f20-effects-qnx out/F20Tools/
cp manifests/F20Tools.manifest out/F20Tools/
[ $effects = 1 ] && cp manifests/F20Tools.xml manifests/F20Tools_ALL_Images.zip out/F20Tools/
chmod 755 out/F20Tools/F20Tools out/F20Tools/f20-*
if [ $effects = 1 ]; then (cd out && sha256sum F20Tools/* > F20Tools.sha256)
else (cd out && sha256sum F20Tools/* variants/*/* > F20Tools.sha256); fi
echo "Staged out/F20Tools, out/variants and out/F20Tools.sha256. Nothing was installed."
