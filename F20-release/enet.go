package main

// Finding the car on a wired ENET adapter and opening SSH to the head unit.
// Adapted from iDriveDeck source/tools/desktop-installer/enet.go and install.go (MIT, see Licenses/iDriveDeck-LICENSE).

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"regexp"
	"sort"
	"sync"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"
)

type endpoint struct {
	Gateway string `json:"gateway"`
	Head    string `json:"head"`
	Local   string `json:"local"`
}

// Car-side addresses must be private or link-local IPv4.
func peerIP(text string) (netip.Addr, error) {
	ip, err := netip.ParseAddr(text)
	if err != nil || !ip.Is4() || !(ip.IsLinkLocalUnicast() || ip.IsPrivate()) {
		return netip.Addr{}, errors.New("use a private IPv4 address on the car adapter")
	}
	b := ip.As4()
	if ip.IsLinkLocalUnicast() && (b[2] == 0 || b[2] == 255) {
		return netip.Addr{}, errors.New("use a usable ENET link-local address")
	}
	return ip, nil
}

var addressTag = regexp.MustCompile(`DIAGADR(10|62|63)`)

// discover broadcasts the ENET vehicle identification request (UDP 6811) on every 169.254.x.x adapter.
// DIAGADR10 answers are the gateway; 62/63 are the head unit.
func discover() ([]endpoint, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	var locals []string
	for _, a := range addrs {
		if p, e := netip.ParsePrefix(a.String()); e == nil {
			if ip, e := peerIP(p.Addr().String()); e == nil && ip.IsLinkLocalUnicast() {
				locals = append(locals, ip.String())
			}
		}
	}
	if len(locals) == 0 {
		return nil, errors.New("no 169.254.x.x adapter found; check the ENET cable")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var found []endpoint
	for _, local := range locals {
		wg.Add(1)
		go func(local string) {
			defer wg.Done()
			gateways, heads := broadcast(local)
			for _, h := range heads {
				gw := ""
				if len(gateways) > 0 {
					gw = gateways[0]
				}
				mu.Lock()
				found = append(found, endpoint{gw, h, local})
				mu.Unlock()
			}
			if len(heads) == 0 {
				gw, head := "", ""
				if len(gateways) > 0 {
					gw = gateways[0]
				}
				for _, h := range []string{"169.254.199.119", "169.254.199.99"} { // usual head unit addresses
					if c, err := enetDial(local, h, "22", 1500*time.Millisecond); err == nil {
						c.Close()
						head = h
						break
					}
				}
				if gw != "" || head != "" { // a gateway alone is enough for the Headunit reader
					mu.Lock()
					found = append(found, endpoint{gw, head, local})
					mu.Unlock()
				}
			}
		}(local)
	}
	wg.Wait()
	sort.Slice(found, func(i, j int) bool { return found[i].Head < found[j].Head })
	if len(found) == 0 {
		return nil, errors.New("no head unit answered; enter its IP by hand, or check cable, ignition and firewall")
	}
	return found, nil
}

func broadcast(local string) (gateways, heads []string) {
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		var err error
		if e := c.Control(func(fd uintptr) { err = enableBroadcast(fd) }); e != nil {
			return e
		}
		return err
	}}
	conn, err := lc.ListenPacket(context.Background(), "udp4", local+":0")
	if err != nil {
		return
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(1800 * time.Millisecond))
	dest := &net.UDPAddr{IP: net.IPv4(169, 254, 255, 255), Port: 6811}
	if _, err := conn.WriteTo([]byte{0, 0, 0, 0, 0, 0x11}, dest); err != nil {
		return
	}
	seen := map[string]bool{}
	buf := make([]byte, 4096)
	for {
		n, remote, err := conn.ReadFrom(buf)
		if err != nil {
			break
		}
		if n < 6 || buf[4] != 0 || buf[5] != 0x11 {
			continue
		}
		ip := remote.(*net.UDPAddr).IP.String()
		if _, err := peerIP(ip); err != nil || ip == local || seen[ip] {
			continue
		}
		tag := addressTag.FindSubmatch(buf[6:n])
		if len(tag) != 2 {
			continue
		}
		seen[ip] = true
		if string(tag[1]) == "10" {
			gateways = append(gateways, ip)
		} else {
			heads = append(heads, ip)
		}
	}
	return
}

func enetDial(local, host, port string, limit time.Duration) (net.Conn, error) {
	if _, err := peerIP(host); err != nil {
		return nil, err
	}
	d := net.Dialer{Timeout: limit}
	if local != "" {
		if _, err := peerIP(local); err != nil {
			return nil, err
		}
		d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(local)}
	}
	return d.Dial("tcp4", net.JoinHostPort(host, port))
}

// sshConnect opens SSH with the legacy algorithms the head unit needs. The password is the one the
// owner types (nothing is built in). The host key is accepted only if its fingerprint equals `expect`;
// with expect == "" it connects once just to report the fingerprint, and the caller asks the owner.
func sshConnect(local, head, password, expect string) (*ssh.Client, string, error) {
	observed := ""
	cfg := &ssh.ClientConfig{
		User: "root",
		Config: ssh.Config{
			KeyExchanges: append(append([]string{}, ssh.SupportedAlgorithms().KeyExchanges...),
				"diffie-hellman-group14-sha1", "diffie-hellman-group1-sha1"),
			Ciphers: append(append([]string{}, ssh.SupportedAlgorithms().Ciphers...), "aes128-cbc", "aes256-cbc", "3des-cbc"),
			MACs:    append(append([]string{}, ssh.SupportedAlgorithms().MACs...), "hmac-sha1", "hmac-sha1-96"),
		},
		HostKeyAlgorithms: append(append([]string{}, ssh.SupportedAlgorithms().HostKeys...), "ssh-rsa", "ssh-dss"),
		Auth:              []ssh.AuthMethod{ssh.Password(password)},
		Timeout:           6 * time.Second,
	}
	cfg.HostKeyCallback = func(_ string, _ net.Addr, key ssh.PublicKey) error {
		observed = ssh.FingerprintSHA256(key)
		if expect == "" || observed != expect {
			return errors.New("fingerprint not confirmed")
		}
		return nil
	}
	c, err := enetDial(local, head, "22", 4*time.Second)
	if err != nil {
		return nil, "", err
	}
	conn, chans, reqs, err := ssh.NewClientConn(c, net.JoinHostPort(head, "22"), cfg)
	if err != nil {
		c.Close()
		return nil, observed, err
	}
	return ssh.NewClient(conn, chans, reqs), observed, nil
}
