package config

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func defaultBasePortsForGOOS(goos string) (dashboard, api int) {
	dashboard, api = 9121, 8643
	// Docker Desktop on Windows can fail binding localhost ports in the 8xxx/9xxx
	// range because WSL2/Hyper-V/WinNAT reserve excluded port ranges even when
	// no process is listening. Start higher, then still verify each candidate.
	if goos == "windows" {
		dashboard, api = 19121, 18643
	}
	return dashboard, api
}

type portBlocker map[int]string

func (b portBlocker) add(port int, reason string) {
	if port <= 0 || port > 65535 {
		return
	}
	if _, ok := b[port]; !ok {
		b[port] = reason
	}
}

func (b portBlocker) addRange(start, end int, reason string) {
	if start <= 0 || end <= 0 || end < start {
		return
	}
	if end > 65535 {
		end = 65535
	}
	for p := start; p <= end; p++ {
		b.add(p, reason)
	}
}

func blockedPorts() portBlocker {
	blocked := portBlocker{}
	if runtime.GOOS == "windows" {
		for _, proto := range []string{"ipv4", "ipv6"} {
			out, err := exec.Command("netsh", "interface", proto, "show", "excludedportrange", "protocol=tcp").Output()
			if err == nil {
				parseWindowsExcludedPorts(string(out), blocked, proto+" excluded range")
			}
		}
	}
	return blocked
}

var excludedRangeLine = regexp.MustCompile(`(?m)^\s*(\d+)\s+(\d+)\b`)

func parseWindowsExcludedPorts(out string, blocked portBlocker, reason string) {
	for _, m := range excludedRangeLine.FindAllStringSubmatch(out, -1) {
		start, _ := strconv.Atoi(m[1])
		end, _ := strconv.Atoi(m[2])
		blocked.addRange(start, end, reason)
	}
}

func canBindLocalPort(port int) bool {
	if port <= 0 || port > 65535 {
		return false
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	// Give Windows a tiny moment to release the probe socket. Best-effort only.
	if runtime.GOOS == "windows" {
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

func choosePort(base int, used map[int]bool, blocked portBlocker) int {
	for p := base; p <= 65535; p++ {
		if used[p] {
			continue
		}
		if _, reserved := blocked[p]; reserved {
			continue
		}
		// Cross-platform safety check: catches active listeners and, on Windows,
		// excluded ranges that netsh may not report or that changed dynamically.
		if !canBindLocalPort(p) {
			continue
		}
		return p
	}
	return base
}

func envPort(name string, fallback int) int {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return fallback
	}
	p, err := strconv.Atoi(v)
	if err != nil || p <= 0 || p > 65535 {
		return fallback
	}
	return p
}

var getenv = os.Getenv
