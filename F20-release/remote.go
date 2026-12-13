package main

// The installer talks to the head unit only through this small set of file operations.
// sshCar implements them with plain QNX shell commands over one SSH connection; tests use an
// in-memory car (install_test.go). Every path is checked against safePath before it reaches a shell.

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/ssh"
)

type car interface {
	Run(cmd string) (string, error)             // read-only information commands
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, mode uint32) error
	Mkdir(path string) error                    // fails if the path exists (used as a lock)
	Move(from, to string) error                 // fails if the target exists
	Exists(path string) bool
	List(dir string) ([]string, error)
	RemoveTree(path string) error               // only inside a transaction folder of ours
	Rmdir(path string) error                    // removes an empty folder (the install lock)
}

var safePath = regexp.MustCompile(`^/var/opt/hmi/data/ID5(/[A-Za-z0-9_.+-]+)*$`)

func checkPath(p string) error {
	if !safePath.MatchString(p) || strings.Contains(p, "/../") || strings.HasSuffix(p, "/..") {
		return fmt.Errorf("refusing unexpected path %q", p)
	}
	return nil
}

type sshCar struct{ client *ssh.Client }

const outputLimit = 64 << 20

func (c sshCar) exec(cmd string, stdin []byte) ([]byte, error) {
	s, err := c.client.NewSession()
	if err != nil {
		return nil, err
	}
	defer s.Close()
	var out, errOut bytes.Buffer
	s.Stdout, s.Stderr = &out, &errOut
	if stdin != nil {
		s.Stdin = bytes.NewReader(stdin)
	}
	if err := s.Run(cmd); err != nil {
		msg := strings.TrimSpace(errOut.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	if out.Len() > outputLimit {
		return nil, errors.New("reply too large")
	}
	return out.Bytes(), nil
}

func (c sshCar) Run(cmd string) (string, error) {
	out, err := c.exec(cmd, nil)
	return string(out), err
}

func (c sshCar) ReadFile(p string) ([]byte, error) {
	if !strings.HasPrefix(p, "/opt/hmi/ID5/lib/") {
		if err := checkPath(p); err != nil {
			return nil, err
		}
	}
	return c.exec("cat '"+p+"'", nil)
}

func (c sshCar) WriteFile(p string, data []byte, mode uint32) error {
	if err := checkPath(p); err != nil {
		return err
	}
	_, err := c.exec(fmt.Sprintf("cat > '%s' && chmod %o '%s'", p, mode, p), data)
	return err
}

func (c sshCar) Mkdir(p string) error {
	if err := checkPath(p); err != nil {
		return err
	}
	_, err := c.exec("mkdir '"+p+"'", nil)
	return err
}

func (c sshCar) Move(from, to string) error {
	if err := checkPath(from); err != nil {
		return err
	}
	if err := checkPath(to); err != nil {
		return err
	}
	_, err := c.exec("test ! -e '"+to+"' && test ! -L '"+to+"' && mv '"+from+"' '"+to+"'", nil)
	return err
}

func (c sshCar) Exists(p string) bool {
	if checkPath(p) != nil {
		return false
	}
	_, err := c.exec("test -e '"+p+"'", nil)
	return err == nil
}

func (c sshCar) List(dir string) ([]string, error) {
	if err := checkPath(dir); err != nil {
		return nil, err
	}
	out, err := c.exec("ls -1 '"+dir+"'", nil)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			names = append(names, line)
		}
	}
	return names, nil
}

func (c sshCar) RemoveTree(p string) error {
	if err := checkPath(p); err != nil || !strings.HasPrefix(p, root+"/F20Tools-tx-") {
		return fmt.Errorf("refusing to remove %q", p)
	}
	_, err := c.exec("rm -r '"+p+"'", nil)
	return err
}

func (c sshCar) Rmdir(p string) error {
	if err := checkPath(p); err != nil {
		return err
	}
	_, err := c.exec("rmdir '"+p+"'", nil)
	return err
}
