# Host checks (run from source/native):  make -f host-test.mk test
# Need only g++ and Python 3. No car, no QNX, no BMW files.
CXX ?= g++
PYTHON ?= python3
HOST = $(CXX) -std=gnu++98 -O1 -w -fno-access-control -DF20_HOST_TEST -Isdk -Isrc/common -Itests
SRC = src/plugins/f20_tools.cpp src/common/f20_spawn.h src/common/plugin_factory.h tests/fake_bmw.cpp

.PHONY: test restart-cases layout sim clean
test: build/test-v01 build/test-full restart-cases layout
	./build/test-v01
	./build/test-full
	$(PYTHON) -c "import xml.etree.ElementTree as E; E.parse('manifests/F20Tools.xml'); E.parse('manifests/F20Tools.manifest'); print('XML OK')"

build/test-v01: tests/test_f20_tools.cpp $(SRC)
	mkdir -p build
	$(HOST) tests/test_f20_tools.cpp tests/fake_bmw.cpp -o $@

build/test-full: tests/test_f20_tools.cpp $(SRC)
	mkdir -p build
	$(HOST) -DF20_WITH_EFFECTS tests/test_f20_tools.cpp tests/fake_bmw.cpp -o $@

# Restart iDrive happy / edge cases (tests/RESTART-TEST-CASES.md)
restart-cases: build/test-restart-cases
	./build/test-restart-cases

build/test-restart-cases: tests/test_restart_cases.cpp tests/sim_clock.h $(SRC)
	mkdir -p build
	$(HOST) tests/test_restart_cases.cpp tests/fake_bmw.cpp -o $@

# Page layout + Hello BMW checks, for the full page and every installer choice (tests/HELLO-BMW-TEST-CASES.md)
layout:
	$(PYTHON) tests/check_layout.py
	$(PYTHON) ../tools/make_f20tools.py --variants build/variants
	$(PYTHON) tests/check_layout.py --dir build/variants/restart --features restart
	$(PYTHON) tests/check_layout.py --dir build/variants/hello --features hello
	$(PYTHON) tests/check_layout.py --dir build/variants/restart+hello --features restart,hello

# Interactive simulator: ./build/restart-sim  (or ./build/restart-sim --demo)
sim: build/restart-sim

build/restart-sim: simulator/restart_sim.cpp tests/sim_clock.h src/common/f20_version.h $(SRC)
	mkdir -p build
	$(HOST) simulator/restart_sim.cpp tests/fake_bmw.cpp -o $@

clean:
	rm -rf build
