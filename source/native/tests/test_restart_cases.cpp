// Restart iDrive: happy cases and edge cases, run on the PC against the fake BMW framework,
// fake processes (no real restart ever happens) and a virtual clock. Case list: tests/RESTART-TEST-CASES.md
//   make -f host-test.mk restart-cases
#include "sim_clock.h"
#include "../src/plugins/f20_tools.cpp"
#include <stdio.h>

std::vector<F20FakeProc> f20_fake_procs;
bool f20_fake_spawn_fails;

static const char kHelper[] = F20_PLUGIN_DIR "/f20-restart-qnx";
static int failures, cases;
static const char* current;

static void check(bool ok, const char* what) {
    if (!ok) { printf("  FAIL %s: %s\n", current, what); ++failures; }
}

// One fresh plugin per case.
struct Car {
    F20Tools* app;
    SimClock<F20Tools>* clock;
    Car() {
        static char storage[16];
        fake_reset();
        f20_fake_procs.clear();
        f20_fake_spawn_fails = false;
        bmw::RHMIInterfaceVersion v = {1};
        bmw::IDispatcher& d = *reinterpret_cast<bmw::IDispatcher*>(storage);
        const bmw::Bundle& b = *reinterpret_cast<const bmw::Bundle*>(storage);
        app = new F20Tools(d, bmw::BasicString<char>("F20Tools"), 1u, 0u, v, b, b);
        app->onInit();
        clock = new SimClock<F20Tools>(app);
    }
    ~Car() { delete clock; delete app; }
    void press() { bmw::Parcel none; fake_fire(0, 32u, none); clock->collect(); }
    void wait(unsigned ms) { clock->advance(ms); }
    void page(bool shown) { bmw::Parcel e(shown); fake_fire(100u, 11u, e); clock->collect(); }
    std::string status() {
        for (size_t i = fake_updates.size(); i-- > 0;)
            if (fake_updates[i].model == 54u && fake_updates[i].kind == 's') return fake_updates[i].text;
        return "";
    }
    int restarts() {   // how many times the restart helper was started
        int n = 0;
        for (size_t i = 0; i < f20_fake_procs.size(); ++i) n += f20_fake_procs[i].args == kHelper;
        return n;
    }
    // The helper rebooted the car: the plugin never sees it end. Here: it exits without rebooting.
    void helperExits() { for (size_t i = 0; i < f20_fake_procs.size(); ++i) f20_fake_procs[i].alive = false; }
};

#define CASE(id, name) current = id " " name; ++cases; printf("%s\n", current);

int main() {
    // ---------------- Happy cases ----------------
    { CASE("H1", "page opens with 'asks first'");
      Car c; check(c.status() == "asks first", "status"); check(c.restarts() == 0, "no restart"); }

    { CASE("H2", "first press only asks");
      Car c; c.press();
      check(c.status() == "Press again to restart", "status"); check(c.restarts() == 0, "no restart"); }

    { CASE("H3", "second press 1 s later restarts");
      Car c; c.press(); c.wait(1000); c.press();
      check(c.restarts() == 1, "one restart"); check(c.status() == "Restarting iDrive...", "status"); }

    { CASE("H4", "second press at 4.9 s still restarts");
      Car c; c.press(); c.wait(4900); c.press(); check(c.restarts() == 1, "one restart"); }

    { CASE("H5", "unanswered question returns to 'asks first' after 5 s");
      Car c; c.press(); c.wait(5000);
      check(c.status() == "asks first", "status"); check(c.restarts() == 0, "no restart"); }

    { CASE("H6", "restart helper started with the right path and nothing else");
      Car c; c.press(); c.press();
      check(f20_fake_procs.size() == 1 && f20_fake_procs[0].args == kHelper, "exact command"); }

    // ---------------- Edge cases ----------------
    { CASE("E1", "second press exactly at 5.0 s only asks again (window closed)");
      Car c; c.press(); c.wait(5000); c.press();
      check(c.restarts() == 0, "no restart"); check(c.status() == "Press again to restart", "asks again"); }

    { CASE("E2", "press, expire, press, press restarts once");
      Car c; c.press(); c.wait(6000); c.press(); c.wait(500); c.press(); check(c.restarts() == 1, "one restart"); }

    { CASE("E3", "three fast presses start only one restart");
      Car c; c.press(); c.press(); c.press(); check(c.restarts() == 1, "one restart"); }

    { CASE("E4", "presses while restarting are ignored");
      Car c; c.press(); c.press(); c.wait(2000);
      for (int i = 0; i < 10; ++i) { c.press(); c.wait(100); }
      check(c.restarts() == 1, "one restart"); check(c.status() == "Restarting iDrive...", "status"); }

    { CASE("E5", "helper cannot start (file missing)");
      Car c; f20_fake_spawn_fails = true; c.press(); c.press();
      check(c.status() == "Could not start the restart", "error shown"); check(c.restarts() == 0, "nothing ran");
      f20_fake_spawn_fails = false; c.press();
      check(c.status() == "Press again to restart", "can try again, asks first"); }

    { CASE("E6", "helper ends but iDrive did not restart");
      Car c; c.press(); c.press(); c.helperExits(); c.wait(200);
      check(c.status() == "iDrive did not restart", "error shown");
      c.press(); check(c.status() == "Press again to restart", "next press asks again");
      c.press(); check(c.restarts() == 2, "second attempt possible"); }

    { CASE("E7", "old 5 s timer cannot cancel a newer question");
      Car c; f20_fake_spawn_fails = true;
      c.press(); c.wait(1000); c.press();            // t=1 s: attempt fails, first timer still due at 5 s
      f20_fake_spawn_fails = false;
      c.wait(2000); c.press();                        // t=3 s: new question, its window ends at 8 s
      c.wait(2500);                                   // t=5.5 s: old timer fired at 5 s
      check(c.status() == "Press again to restart", "still asking");
      c.press(); check(c.restarts() == 1, "restart at 5.5 s"); }

    { CASE("E8", "leaving the page cancels the question");
      Car c; c.page(true); c.press(); c.page(false);
      check(c.status() == "asks first", "cancelled");
      c.page(true); c.press(); check(c.restarts() == 0, "press after coming back only asks"); }

    { CASE("E9", "showing the page again does not cancel");
      Car c; c.press(); c.page(true); c.press(); check(c.restarts() == 1, "restart"); }

    { CASE("E10", "iDrive closes the plugin while asking");
      Car c; c.press(); c.app->onFinalize(); c.wait(6000);
      check(c.restarts() == 0, "no restart"); check(c.status() == "asks first", "status reset"); }

    { CASE("E11", "no timers left running after the question expires");
      Car c; c.press(); c.wait(5000); check(c.clock->pending() == 0, "timer queue empty"); }

    { CASE("E12", "watch timer stops after a failed restart");
      Car c; c.press(); c.press(); c.helperExits(); c.wait(5000); check(c.clock->pending() == 0, "no polling"); }

    { CASE("E13", "screen-effect buttons do nothing in v0.1");
      Car c; bmw::Parcel none; fake_fire(0, 21u, none); fake_fire(0, 22u, none); fake_fire(0, 23u, none);
      check(f20_fake_procs.empty(), "no process started"); }

    { CASE("E14", "unknown timer message is passed on to iDrive");
      Car c; bmw::Parcel d; check(c.app->invokeDataUpdate(0x12345678u, d) == false, "handed to base class"); }

    { CASE("E15", "many cycles of ask and expire stay consistent");
      Car c; for (int i = 0; i < 50; ++i) { c.press(); c.wait(5000); }
      check(c.status() == "asks first" && c.restarts() == 0, "no restart, status ok");
      check(c.clock->pending() == 0, "no leftover timers"); }

    // ---------------- Hello BMW (v1.0.1) ----------------
    // The Hello BMW tile is an hmiAction: iDrive itself opens page 102, so the plugin only sees page 100
    // hidden (opening Hello) and shown again (Close).
    { CASE("H7", "open Hello BMW and Close back: page is unchanged");
      Car c; c.page(true); c.page(false); c.page(true);
      check(c.status() == "asks first", "status"); check(c.restarts() == 0, "no restart");
      check(f20_fake_procs.empty(), "no process started"); }

    { CASE("E16", "opening Hello BMW while Restart asks cancels the question");
      Car c; c.press(); c.page(false); c.page(true);
      check(c.status() == "asks first", "status reset"); c.press();
      check(c.restarts() == 0, "press after Close only asks"); check(c.status() == "Press again to restart", "asks"); }

    { CASE("E17", "Hello BMW / Close actions sent to the plugin by mistake do nothing");
      Car c; bmw::Parcel none; fake_fire(0, 41u, none); fake_fire(0, 43u, none);
      check(f20_fake_procs.empty(), "no process started"); check(c.status() == "asks first", "status"); }

    printf("\n%d cases, %d failed checks\n", cases, failures);
    return failures ? 1 : 0;
}
