# Host checks (run from source/native):  make -f host-test.mk test
# Need only g++ and Python 3. No car, no QNX, no BMW files.
CXX ?= g++
PYTHON ?= python3
HOST = $(CXX) -std=gnu++98 -O1 -w -fno-access-control -DF20_HOST_TEST -Isdk -Isrc/common -Itests
SRC = src/plugins/f20_tools.cpp src/common/f20_spawn.h src/common/plugin_factory.h tests/fake_bmw.cpp

.PHONY: test layout clean
test: build/test-v01 build/test-full layout
	./build/test-v01
	./build/test-full
	$(PYTHON) -c "import xml.etree.ElementTree as E; E.parse('manifests/F20Tools.xml'); E.parse('manifests/F20Tools.manifest'); print('XML OK')"

build/test-v01: tests/test_f20_tools.cpp $(SRC)
	mkdir -p build
	$(HOST) tests/test_f20_tools.cpp tests/fake_bmw.cpp -o $@

build/test-full: tests/test_f20_tools.cpp $(SRC)
	mkdir -p build
	$(HOST) -DF20_WITH_EFFECTS tests/test_f20_tools.cpp tests/fake_bmw.cpp -o $@

# Page layout checks (tests/check_layout.py), for the page in manifests/ and the --with-effects page.
# (v1.0.1.5: Restart iDrive cases, Hello BMW layout cases and the Restart simulator moved out with the
# features; the add-ons are tested in F20-release: go test ./..., and simulated with the installer --simulate.)
layout:
	$(PYTHON) tests/check_layout.py
	$(PYTHON) ../tools/make_f20tools.py --with-effects --out build/effects
	$(PYTHON) tests/check_layout.py --dir build/effects --effects

clean:
	rm -rf build
