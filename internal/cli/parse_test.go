package cli

import (
	"maps"
	"strings"
	"testing"
)

func TestParseRequest(t *testing.T) {
	tests := []struct {
		line    string
		command string
		args    map[string]string
	}{
		{"", "help", map[string]string{}},
		{"status", "status", map[string]string{}},
		{"--version", "version", map[string]string{}},
		{"-v", "version", map[string]string{}},
		{"--help", "help", map[string]string{}},
		{"-h", "help", map[string]string{}},
		{"update", "update", map[string]string{}},
		{"stop", "stop", map[string]string{}},
		{"version", "version", map[string]string{}},
		{"disconnect -s 7", "disconnect", map[string]string{"service": "7"}},
		{"disconnect 7", "disconnect", map[string]string{"service": "7"}},
		{"disconnect", "disconnect", map[string]string{}},
		{"connect -h 10.0.0.1 -p 2222 -s 3", "connect", map[string]string{"host": "10.0.0.1", "port": "2222", "service": "3"}},
		{"connect ssh -s 3", "connect", map[string]string{"type": "ssh", "service": "3"}},
	}

	for _, test := range tests {
		req, err := parseRequest(strings.Fields(test.line))
		if err != nil {
			t.Errorf("parseRequest(%q): %v", test.line, err)
			continue
		}
		if req.Command != test.command || !maps.Equal(req.Args, test.args) {
			t.Errorf("parseRequest(%q) = %q %v, want %q %v", test.line, req.Command, req.Args, test.command, test.args)
		}
	}
}

func TestParseRequestUnknownCommand(t *testing.T) {
	if _, err := parseRequest([]string{"bogus"}); err == nil {
		t.Error("expected an error")
	}
}

func TestParseInstallArgs(t *testing.T) {
	tests := []struct {
		line string
		args map[string]string
	}{
		{"", map[string]string{}},
		{"abc", map[string]string{"token": "abc"}},
		{"abc --no-systemd --devurl http://x", map[string]string{"token": "abc", "no-systemd": "true", "devurl": "http://x"}},
		{"--devurl=http://x abc", map[string]string{"token": "abc", "devurl": "http://x"}},
	}

	for _, test := range tests {
		args, err := parseInstallArgs(strings.Fields(test.line))
		if err != nil || !maps.Equal(args, test.args) {
			t.Errorf("parseInstallArgs(%q) = %v, %v; want %v", test.line, args, err, test.args)
		}
	}
}

func TestParseInstallArgsErrors(t *testing.T) {
	for _, line := range []string{"--devurl", "--unknown", "token1 token2"} {
		if _, err := parseInstallArgs(strings.Fields(line)); err == nil {
			t.Errorf("parseInstallArgs(%q): expected an error", line)
		}
	}
}

func TestIncompleteConnectIsAnError(t *testing.T) {
	if _, err := parseRequest([]string{"connect"}); err == nil {
		t.Error("connect without arguments: expected an error")
	}
	for _, line := range []string{"ssh", "ssh -s", "ssh name", "p2p", "p2p -s x", "p2p -p 1"} {
		fields := strings.Fields(line)
		if _, err := parseClientConnect(fields[0], fields[1:]); err == nil {
			t.Errorf("connect %s: expected an error", line)
		}
	}
}

func TestParseClientConnect(t *testing.T) {
	for _, line := range []string{"-p 2222 -s name", "-s name -p 2222"} {
		options, err := parseClientConnect("p2p", strings.Fields(line))
		if err != nil || options != (clientConnectOptions{service: "name", port: "2222"}) {
			t.Errorf("%q: %+v, %v", line, options, err)
		}
	}
}
