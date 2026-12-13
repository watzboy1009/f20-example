/* Start and watch helper programs from a plugin without blocking the HMI.
 * Adapted from iDriveDeck source/native/src/appearance/mtools_spawn.h (MIT, see THIRD-PARTY-NOTICES.md).
 * With F20_HOST_TEST the same calls go to an in-memory fake, so the plugin logic runs on a PC. */
#ifndef F20_SPAWN_H
#define F20_SPAWN_H

#include <errno.h>
#include <signal.h>
#include <string.h>
#include <sys/types.h>

#ifndef F20_HOST_TEST
#include <fcntl.h>
#include <spawn.h>
#include <sys/wait.h>
#include <unistd.h>

/* Child gets /dev/null as stdin, the log (or /dev/null) as stdout/stderr, default signals and an environment
 * that finds the car's graphics libraries. Returns the pid, or -1. */
static inline pid_t f20_spawn(const char* const* argv, const char* log_path) {
    static char ld_path[] = "LD_LIBRARY_PATH=/lib:/usr/lib:/boot/lib:/opt/sys/lib:/fs/sda0/lib:/lib/graphics/omap5430";
    static char graphics_root[] = "GRAPHICS_ROOT=/lib/graphics/omap5430";
    char* environment[] = {ld_path, graphics_root, 0};
    int null_fd = open("/dev/null", O_RDWR);
    int out_fd = -1;
    int fds[3];
    struct inheritance inherit;
    pid_t child;
    if (null_fd < 0) return -1;
    if (log_path) out_fd = open(log_path, O_WRONLY | O_CREAT | O_APPEND, 0644);
    fds[0] = null_fd;
    fds[1] = out_fd >= 0 ? out_fd : null_fd;
    fds[2] = out_fd >= 0 ? out_fd : null_fd;
    memset(&inherit, 0, sizeof inherit);
    inherit.flags = SPAWN_SETSIGDEF | SPAWN_SETSIGMASK;
    sigfillset(&inherit.sigdefault);
    sigemptyset(&inherit.sigmask);
    child = spawn(argv[0], 3, fds, &inherit, (char* const*)argv, environment);
    close(null_fd);
    if (out_fd >= 0) close(out_fd);
    return child;
}

/* 1 once the child has ended (the HMI may ignore SIGCHLD, so ECHILD alone is not proof: check ESRCH). */
static inline int f20_reap(pid_t child) {
    int status = 0;
    pid_t r;
    if (child <= 0) return 1;
    do { r = waitpid(child, &status, WNOHANG); } while (r < 0 && errno == EINTR);
    if (r == 0 || (r < 0 && errno == ECHILD && (kill(child, 0) == 0 || errno != ESRCH))) return 0;
    return 1;
}

static inline void f20_stop(pid_t child) { if (child > 0) kill(child, SIGTERM); }

#else  /* F20_HOST_TEST: fake processes */
#include <string>
#include <vector>
struct F20FakeProc { pid_t pid; std::string args; bool alive; };
extern std::vector<F20FakeProc> f20_fake_procs;
extern bool f20_fake_spawn_fails;   /* set to make the next spawns fail, like a missing helper file */
static inline pid_t f20_spawn(const char* const* argv, const char*) {
    if (f20_fake_spawn_fails) return -1;
    F20FakeProc p;
    p.pid = (pid_t)(1000 + f20_fake_procs.size());
    for (int i = 0; argv[i]; ++i) { if (i) p.args += ' '; p.args += argv[i]; }
    p.alive = true;
    f20_fake_procs.push_back(p);
    return p.pid;
}
static inline F20FakeProc* f20_fake_find(pid_t pid) {
    for (size_t i = 0; i < f20_fake_procs.size(); ++i) if (f20_fake_procs[i].pid == pid) return &f20_fake_procs[i];
    return 0;
}
static inline int f20_reap(pid_t child) { F20FakeProc* p = f20_fake_find(child); return !p || !p->alive; }
static inline void f20_stop(pid_t child) { F20FakeProc* p = f20_fake_find(child); if (p) p->alive = false; }
#endif

#endif
