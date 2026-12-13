// F20 Tools simulator: Restart iDrive and Hello BMW on your PC.
// Runs the real plugin code (src/plugins/f20_tools.cpp) against a fake iDrive, fake processes and a
// virtual clock. Nothing is sent to any car and nothing on the PC restarts.
//
//   make -f host-test.mk sim && ./build/restart-sim          interactive
//   ./build/restart-sim --demo                              runs a scripted walk-through
//
// Commands:  p (or Enter) press Restart iDrive | w N wait N seconds | o open page | l leave page
//            h open Hello BMW | c Close (back to F20 Tools)
//            f helper fails to start (toggle) | e helper ends without restarting | q quit | ? help
#include "../tests/sim_clock.h"
#include "../src/plugins/f20_tools.cpp"
#include "../src/common/f20_version.h"
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

std::vector<F20FakeProc> f20_fake_procs;
bool f20_fake_spawn_fails;

static F20Tools* app;
static SimClock<F20Tools>* simclock;
static unsigned bootAt;      // virtual time of the last (simulated) iDrive start
static int boots = 1;
static bool onHello;          // page 102 (Hello BMW) is showing instead of page 100
static const unsigned kRebootMs = 1500;   // how long the simulated helper takes to restart iDrive

static void boot() {
    static char storage[16];
    fake_reset();
    f20_fake_procs.clear();
    bmw::RHMIInterfaceVersion v = {1};
    bmw::IDispatcher& d = *reinterpret_cast<bmw::IDispatcher*>(storage);
    const bmw::Bundle& b = *reinterpret_cast<const bmw::Bundle*>(storage);
    const unsigned now = simclock ? simclock->now : 0;
    delete simclock;
    delete app;
    app = new F20Tools(d, bmw::BasicString<char>("F20Tools"), 1u, 0u, v, b, b);
    app->onInit();
    simclock = new SimClock<F20Tools>(app);
    simclock->now = now;
    bootAt = now;
    onHello = false;
}

static std::string status() {
    for (size_t i = fake_updates.size(); i-- > 0;)
        if (fake_updates[i].model == 54u && fake_updates[i].kind == 's') return fake_updates[i].text;
    return "";
}

static F20FakeProc* helper() {
    for (size_t i = 0; i < f20_fake_procs.size(); ++i)
        if (f20_fake_procs[i].alive && f20_fake_procs[i].args.find("f20-restart-qnx") != std::string::npos)
            return &f20_fake_procs[i];
    return 0;
}

static void box_line(int width, const std::string& text) {
    char line[96];
    snprintf(line, sizeof line, "%*s%s", (int)(width - text.size()) / 2, "", text.c_str());
    printf("|%-*s|", width, line);
}

static void draw(const char* what) {
    const int width = 24;
    printf("\n  [t = %5.1f s]  %s\n", simclock->now / 1000.0, what);
    if (onHello) {                                  // page 102: full screen, text + Close
        const int full = 2 * width + 3;
        printf("  +"); for (int i = 0; i < full; ++i) putchar('-'); printf("+\n");
        printf("  "); box_line(full, ""); printf("\n");
        printf("  "); box_line(full, "H e l l o   B M W"); printf("\n");
        printf("  "); box_line(full, ""); printf("\n");
        printf("  "); box_line(full, "[ Close ]"); printf("\n");
        printf("  +"); for (int i = 0; i < full; ++i) putchar('-'); printf("+\n");
        return;
    }
    char head[96];
    snprintf(head, sizeof head, "F20 Tools  (iDrive start #%d%s)", boots, f20_fake_spawn_fails ? ", helper will FAIL" : "");
    printf("  %-*s v%s\n", 2 * width + 3 - (int)strlen(F20_VERSION), head, F20_VERSION);
    printf("  +"); for (int i = 0; i < width; ++i) putchar('-'); printf("+ +"); for (int i = 0; i < width; ++i) putchar('-'); printf("+\n");
    printf("  "); box_line(width, "Restart iDrive"); printf(" "); box_line(width, "Hello BMW"); printf("\n");
    printf("  "); box_line(width, status()); printf(" "); box_line(width, "show message"); printf("\n");
    printf("  +"); for (int i = 0; i < width; ++i) putchar('-'); printf("+ +"); for (int i = 0; i < width; ++i) putchar('-'); printf("+\n");
    if (helper()) printf("  helper f20-restart-qnx is running (simulated)\n");
}

// Waits ms of virtual time; a running helper "restarts iDrive" after kRebootMs.
static void wait_ms(unsigned ms) {
    const unsigned end = simclock->now + ms;
    while (simclock->now < end) {
        const unsigned step = end - simclock->now < 100 ? end - simclock->now : 100;
        simclock->advance(step);
        F20FakeProc* h = helper();
        static unsigned started;
        static pid_t seen;
        if (h && h->pid != seen) { seen = h->pid; started = simclock->now; }
        if (h && simclock->now - started >= kRebootMs) {
            printf("\n  *** screen goes dark: iDrive restarts (simulated) ***\n");
            ++boots;
            boot();
            seen = 0;
        }
    }
}

static void help() {
    printf("  p / Enter  press Restart iDrive      w N  wait N seconds (e.g. w 3, w 0.5)\n"
           "  o          open the F20 Tools page   l    leave the page\n"
           "  h          open Hello BMW            c    Close (back to F20 Tools)\n"
           "  f          helper fails to start (toggle, like a missing file)\n"
           "  e          helper ends without restarting iDrive\n"
           "  q          quit                      ?    this help\n");
}

static bool command(const char* raw) {
    char cmd[64];
    snprintf(cmd, sizeof cmd, "%s", raw);
    cmd[strcspn(cmd, "\r\n")] = 0;
    if (onHello && (!cmd[0] || !strcmp(cmd, "p") || !strcmp(cmd, "h"))) {
        printf("  (Hello BMW is showing: only Close (c), wait (w) or quit (q) here)\n");
    } else if (!strcmp(cmd, "h")) {
        // iDrive opens page 102 itself (hmiAction 41): the plugin only sees page 100 hidden.
        bmw::Parcel e(false); fake_fire(100u, 11u, e); simclock->collect();
        onHello = true;
        draw("pressed Hello BMW");
    } else if (!strcmp(cmd, "c")) {
        if (!onHello) { printf("  (Close is only on the Hello BMW page)\n"); return true; }
        // Close = hmiAction 43 back to page 100: the plugin sees page 100 shown again.
        onHello = false;
        bmw::Parcel e(true); fake_fire(100u, 11u, e); simclock->collect();
        draw("pressed Close, back to F20 Tools");
    } else if (!cmd[0] || !strcmp(cmd, "p")) {
        bmw::Parcel none; fake_fire(0, 32u, none); simclock->collect();
        draw("pressed Restart iDrive");
    } else if (cmd[0] == 'w') {
        const double s = atof(cmd + 1);
        if (s <= 0 || s > 3600) { printf("  usage: w SECONDS\n"); return true; }
        wait_ms((unsigned)(s * 1000 + 0.5));
        char what[48]; snprintf(what, sizeof what, "waited %.1f s", s); draw(what);
    } else if (!strcmp(cmd, "o") || !strcmp(cmd, "l")) {
        bmw::Parcel e(cmd[0] == 'o'); fake_fire(100u, 11u, e); simclock->collect();
        draw(cmd[0] == 'o' ? "opened the page" : "left the page");
    } else if (!strcmp(cmd, "f")) {
        f20_fake_spawn_fails = !f20_fake_spawn_fails;
        draw(f20_fake_spawn_fails ? "helper will now fail to start" : "helper starts normally again");
    } else if (!strcmp(cmd, "e")) {
        F20FakeProc* h = helper();
        if (!h) { printf("  (no helper running)\n"); return true; }
        h->alive = false;
        wait_ms(200);
        draw("helper ended without restarting");
    } else if (!strcmp(cmd, "q")) {
        return false;
    } else help();
    return true;
}

int main(int argc, char** argv) {
    boot();
    printf("F20 Tools v%s simulator: Restart iDrive + Hello BMW (fake car", F20_VERSION); printf(", virtual clock; nothing really restarts)\n");
    if (argc > 1 && !strcmp(argv[1], "--demo")) {
        static const struct { const char* cmd; const char* note; } demo[] = {
            {"o", "Open My Vehicle > F20 Tools"},
            {"p", "HAPPY: press once, it only asks"},
            {"w 6", "EDGE: no answer for 6 s, the question expires"},
            {"p", "Ask again"},
            {"w 1", ""},
            {"p", "HAPPY: second press within 5 s"},
            {"w 2", "The helper restarts iDrive"},
            {"f", "EDGE: pretend the helper file is missing"},
            {"p", ""}, {"p", "Second press: the helper cannot start"},
            {"f", ""},
            {"p", ""}, {"p", "Helper starts..."},
            {"e", "EDGE: ...but iDrive does not restart"},
            {"p", "EDGE: leave the page while it asks"},
            {"l", "Leaving cancels the question"},
            {"o", "HAPPY (v1.0.1): open F20 Tools again"},
            {"h", "Press Hello BMW: full-screen page"},
            {"p", "EDGE: Restart is not on this page"},
            {"c", "Close goes back to F20 Tools"},
            {"p", "EDGE: Restart asks, then open Hello BMW"},
            {"h", ""},
            {"c", "Back on F20 Tools: the question was cancelled"},
        };
        for (size_t i = 0; i < sizeof demo / sizeof demo[0]; ++i) {
            if (demo[i].note[0]) printf("\n>>> %s\n", demo[i].note);
            printf("> %s", demo[i].cmd);
            command(demo[i].cmd);
        }
        printf("\nDemo finished.\n");
        return 0;
    }
    draw("iDrive started");
    help();
    char line[128];
    for (;;) {
        printf("\n> ");
        fflush(stdout);
        if (!fgets(line, sizeof line, stdin) || !command(line)) break;
    }
    return 0;
}
