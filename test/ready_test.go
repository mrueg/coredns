package test

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"

	"github.com/miekg/dns"
)

// TestReadySamePluginInServerBlocks checks that /ready reports a plugin that
// several server blocks use as ready only when it is in all of them, and that
// a failed reload leaves nothing of the new configuration behind.
func TestReadySamePluginInServerBlocks(t *testing.T) {
	readyAddr := fmt.Sprintf("127.0.0.1:%d", pickPort(t))
	block := func(listen string) string {
		return listen + ` {
			bind 127.0.0.1
			ready ` + readyAddr + ` {
				monitor continuously
			}
			erratic {
				drop 0
			}
		}
		`
	}

	c, err := CoreDNSServer(block("example.org:0") + block("example.net:0"))
	if err != nil {
		t.Fatalf("Could not get CoreDNS serving instance: %s", err)
	}
	defer func() { c.Stop() }()

	// erratic is ready once it got 3 queries.
	query := func(name string) {
		t.Helper()
		udp, _ := CoreDNSServerPorts(c, 0)
		m := new(dns.Msg)
		m.SetQuestion(name, dns.TypeA)
		for range 3 {
			if _, err := dns.Exchange(m, udp); err != nil {
				t.Fatalf("Could not query %s: %s", name, err)
			}
		}
	}
	expect := func(when string, status int, body string) {
		t.Helper()
		resp, err := http.Get("http://" + readyAddr + "/ready")
		if err != nil {
			t.Fatalf("%s: could not get readiness: %s", when, err)
		}
		defer resp.Body.Close()
		got, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("%s: could not read readiness: %s", when, err)
		}
		if resp.StatusCode != status || string(got) != body {
			t.Errorf("%s: expected %d %q, got %d %q", when, status, body, resp.StatusCode, got)
		}
	}

	expect("no server block ready", http.StatusServiceUnavailable, "erratic")
	// The last server block used to hide the others.
	query("example.net.")
	expect("one server block ready", http.StatusServiceUnavailable, "erratic")
	query("example.org.")
	expect("both server blocks ready", http.StatusOK, "OK")

	// The new instance adds its plugins, then fails to listen on a port in use.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if _, err := c.Restart(NewInput(block("example.org:" + fmt.Sprint(ln.Addr().(*net.TCPAddr).Port)))); err == nil {
		t.Fatal("Expected the reload to fail")
	}
	expect("after a failed reload", http.StatusOK, "OK")
}
