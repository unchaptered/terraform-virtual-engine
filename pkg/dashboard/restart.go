package dashboard

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// FreeAddr stops existing listeners on addr so dashboard can be restarted in-place.
func FreeAddr(addr string) error {
	port, err := portFromAddr(addr)
	if err != nil {
		return err
	}

	pids, err := listeningPIDs(port)
	if err != nil {
		return err
	}
	currentPID := os.Getpid()
	for _, pid := range pids {
		if pid == currentPID {
			continue
		}
		process, err := os.FindProcess(pid)
		if err != nil {
			return fmt.Errorf("find process %d: %w", pid, err)
		}
		if err := process.Signal(syscall.SIGTERM); err != nil {
			return fmt.Errorf("stop process %d on port %s: %w", pid, port, err)
		}
	}

	return waitUntilAddrFree(addr, 2*time.Second)
}

func portFromAddr(addr string) (string, error) {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("split dashboard address %q: %w", addr, err)
	}
	if _, err := strconv.Atoi(port); err != nil {
		return "", fmt.Errorf("invalid dashboard port %q: %w", port, err)
	}
	return port, nil
}

func listeningPIDs(port string) ([]int, error) {
	output, err := exec.Command("lsof", "-ti", "tcp:"+port, "-sTCP:LISTEN").Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok && len(exitError.Stderr) == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("find listener on port %s: %w", port, err)
	}

	lines := strings.Fields(string(output))
	pids := make([]int, 0, len(lines))
	for _, line := range lines {
		pid, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return nil, fmt.Errorf("parse listener pid %q: %w", line, err)
		}
		pids = append(pids, pid)
	}
	return pids, nil
}

func waitUntilAddrFree(addr string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 50*time.Millisecond)
		if err != nil {
			return nil
		}
		conn.Close()
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("address still in use after %s: %s", timeout, addr)
}
