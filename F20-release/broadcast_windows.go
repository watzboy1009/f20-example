// Copied from iDriveDeck source/tools/desktop-installer (MIT, see Licenses/iDriveDeck-LICENSE).
package main

import "golang.org/x/sys/windows"

func enableBroadcast(fd uintptr) error {
	return windows.SetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, windows.SO_BROADCAST, 1)
}
