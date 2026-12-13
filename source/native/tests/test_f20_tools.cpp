// Host test for F20 Tools against the fake BMW framework and fake processes (F20_HOST_TEST).
#include "fake_bmw.h"
#include "../src/plugins/f20_tools.cpp"
#include <stdio.h>

std::vector<F20FakeProc> f20_fake_procs;
bool f20_fake_spawn_fails;
static int failures;
static void check(bool ok, const char* what) { printf("%s %s\n", ok ? "PASS" : "FAIL", what); if (!ok) ++failures; }

static std::string text(unsigned model) {
    for (size_t i = fake_updates.size(); i-- > 0;)
        if (fake_updates[i].model == model && fake_updates[i].kind == 's') return fake_updates[i].text;
    return "";
}
static unsigned image(unsigned model) {
    for (size_t i = fake_updates.size(); i-- > 0;)
        if (fake_updates[i].model == model && fake_updates[i].kind == 'i') return fake_updates[i].number;
    return 0;
}
static int alive() { int n = 0; for (size_t i = 0; i < f20_fake_procs.size(); ++i) n += f20_fake_procs[i].alive; return n; }
static std::string running() {
    for (size_t i = 0; i < f20_fake_procs.size(); ++i) if (f20_fake_procs[i].alive) return f20_fake_procs[i].args;
    return "";
}
// Delivers queued timer messages; keys in `skip` stay queued (to test a timer that has not fired yet).
static void deliver(F20Tools* app, unsigned skip = 0) {
    std::vector<FakePost> due, keep;
    due.swap(fake_posts);
    for (size_t i = 0; i < due.size(); ++i) {
        if (due[i].words.empty()) continue;
        if (due[i].words[0] == skip) { keep.push_back(due[i]); continue; }
        bmw::Parcel data;
        for (size_t j = 1; j < due[i].words.size(); ++j) data.writeUInt32(due[i].words[j]);
        app->invokeDataUpdate(due[i].words[0], data);
    }
    fake_posts.insert(fake_posts.end(), keep.begin(), keep.end());
}
static void press(unsigned action) { bmw::Parcel none; fake_fire(0, action, none); }

int main() {
    static char storage[16];
    fake_reset();
    bmw::RHMIInterfaceVersion version = {1};
    bmw::IDispatcher& d = *reinterpret_cast<bmw::IDispatcher*>(storage);
    const bmw::Bundle& b = *reinterpret_cast<const bmw::Bundle*>(storage);
    F20Tools* app = new F20Tools(d, bmw::BasicString<char>("F20Tools"), 1u, 0u, version, b, b);
    app->onInit();
    check(text(54) == "asks first", "restart tile says it asks first");
    check(alive() == 0, "nothing running at start");

#ifdef F20_WITH_EFFECTS
    check(text(50) == "Off" && text(51) == "Off" && text(52) == "Off", "all effects off at start");
    check(text(54) == "asks first", "restart tile says it asks first");
    check(alive() == 0, "nothing running at start");

    press(21);
    check(text(50) == "On" && image(60) == 59111u, "Snow shows On");
    check(running().find("--mode snow") != std::string::npos, "snow worker started");

    press(22);  // switch to rain
    check(text(50) == "Off" && text(51) == "On", "Rain On, Snow Off right away");
    check(alive() == 0, "snow worker told to stop first");
    deliver(app);
    check(alive() == 1 && running().find("--mode rain") != std::string::npos, "rain worker started after snow ended");

    press(23); press(21);  // quick double switch ends on snow
    deliver(app);
    check(alive() == 1 && running().find("--mode snow") != std::string::npos, "fast switching ends with one snow worker");
    check(text(50) == "On" && text(52) == "Off", "tiles follow the last choice");

    press(21);  // same tile again = off
    deliver(app);
    check(alive() == 0 && text(50) == "Off", "pressing the active effect turns it off");

    press(22);
    f20_fake_procs.back().alive = false;  // worker crashes
    deliver(app);
    check(text(51) == "Off" && text(55).find("stopped") != std::string::npos, "a crashed effect shows Off and a note");

#else
    check(text(50) == "" && alive() == 0, "v0.1: no effect tiles, nothing started");
    press(21);
    check(alive() == 0, "v0.1: effect action is not handled");
#endif
    size_t before = f20_fake_procs.size();
    press(32);
    check(f20_fake_procs.size() == before && text(54) == "Press again to restart", "first restart press only asks");
    deliver(app);  // the 5 s window ends
    check(text(54) == "asks first", "confirmation expires");
    press(32);
    deliver(app, kDisarm);  // window still open
    press(32);
    check(f20_fake_procs.size() == before + 1 && running() == F20_PLUGIN_DIR "/f20-restart-qnx", "second press within the window restarts");
    check(text(54) == "Restarting iDrive...", "restart status shown");

#ifdef F20_WITH_EFFECTS
    press(31);
    check(text(53) == "Coming in a later version", "car picture is a placeholder");

    for (size_t i = 0; i < f20_fake_procs.size(); ++i) f20_fake_procs[i].alive = false;
    press(21);
    app->onFinalize();
    check(alive() == 0, "finalize stops the effect");

#endif
    delete app;
    printf(failures ? "%d FAILED\n" : "all passed\n", failures);
    return failures ? 1 : 0;
}
