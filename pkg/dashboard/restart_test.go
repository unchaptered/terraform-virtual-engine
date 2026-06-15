package dashboard

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPortFromAddrExtractsPort(t *testing.T) {
	port, err := portFromAddr("127.0.0.1:8174")
	if err != nil {
		t.Fatalf("portFromAddr returned error: %v", err)
	}
	if port != "8174" {
		t.Fatalf("expected port 8174, got %s", port)
	}
}

func TestFreeAddrKillsExistingListener(t *testing.T) {
	if os.Getenv("TVE_CHILD_LISTENER") == "1" {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("child listen: %v", err)
		}
		_, port, err := net.SplitHostPort(listener.Addr().String())
		if err != nil {
			t.Fatalf("child split addr: %v", err)
		}
		fmt.Println(port)
		select {}
	}

	child := startChildListener(t)
	defer child.Process.Kill()

	addr := "127.0.0.1:" + child.port
	if err := FreeAddr(addr); err != nil {
		t.Fatalf("FreeAddr returned error: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 50*time.Millisecond)
		if err != nil {
			return
		}
		conn.Close()
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("expected %s to become free", addr)
}

type childListener struct {
	Process interface{ Kill() error }
	port    string
}

func startChildListener(t *testing.T) childListener {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=TestFreeAddrKillsExistingListener")
	cmd.Env = append(os.Environ(), "TVE_CHILD_LISTENER=1")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start child listener: %v", err)
	}

	buf := make([]byte, 32)
	n, err := stdout.Read(buf)
	if err != nil {
		cmd.Process.Kill()
		t.Fatalf("read child port: %v", err)
	}
	port := strings.TrimSpace(string(buf[:n]))
	if _, err := strconv.Atoi(port); err != nil {
		cmd.Process.Kill()
		t.Fatalf("invalid child port %q: %v", port, err)
	}
	return childListener{Process: cmd.Process, port: port}
}
