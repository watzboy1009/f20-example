/* f20-restart-qnx: flush storage and restart the head unit (same call as iDriveDeck's
 * deck-accent-qnx --restart, MIT, see THIRD-PARTY-NOTICES.md). Only F20 Tools starts it,
 * and only after the owner pressed "Restart iDrive" twice. Exit 1 means the restart did not happen. */
#define _QNX_SOURCE
#include <stdio.h>
#include <unistd.h>
#include <sys/sysmgr.h>

int main(void) {
    sync();
    if (sysmgr_reboot() < 0) { perror("iDrive restart"); return 1; }
    sleep(10);
    return 1;
}
