package traefik_realip

import (
	"net"
	"reflect"
	"strings"
	"testing"
)

func TestMatchLength(t *testing.T) {
	trustedIPs, _, err := newTrustedIPs([]string{
		"2a02:26f0::/32", "38.0.0.0/8", "::ffff:10.0.0.0/104",
		"192.168.0.0/16", "192.168.1.0/24", "203.0.113.7/32", "::1/128",
	})
	if err != nil {
		t.Fatal(err)
	}

	for ip, want := range map[string]bool{
		"2a02:26f0::1":    true,
		"2a02:26f1::1":    false,
		"42.2.38.240":     false, // the first 32 bits of 2a02:26f0::
		"38.1.2.3":        true,
		"2600:1400::1":    false, // 0x26 = 38
		"10.1.2.3":        true,  // IPv4-mapped CIDR
		"::ffff:10.1.2.3": true,
		"11.1.2.3":        false,
		"192.168.1.255":   true, // both nested ranges
		"192.168.2.1":     true, // only the wider range
		"192.169.0.0":     false,
		"203.0.113.7":     true,
		"203.0.113.8":     false,
		"::1":             true,
		"::2":             false,
	} {
		if got := matchLength(trustedIPs, net.ParseIP(ip)) >= 0; got != want {
			t.Errorf("%s is contained = %v, want %v", ip, got, want)
		}
	}
	for ip, want := range map[string]int{"192.168.1.255": 24, "192.168.2.1": 16, "10.1.2.3": 8, "": -1} {
		if got := matchLength(trustedIPs, net.ParseIP(ip)); got != want {
			t.Errorf("matchLength(%q) = %d, want %d", ip, got, want)
		}
	}
}

func TestInvalidTrustedIPs(t *testing.T) {
	for _, entry := range []string{
		"invalid-cidr", "192.168.1.0/33", "2001:db8::/129", "192.168.1", "", "# nothing\n", "10.0.0.0/8\nnope",
	} {
		if _, _, err := newTrustedIPs([]string{entry}); err == nil {
			t.Errorf("newTrustedIPs accepted %q", entry)
		}
	}
}

func TestNormalRanges(t *testing.T) {
	_, got, err := newTrustedIPs([]string{"10.0.0.1", "10.1.2.3/8", "2001:DB8::1", "::ffff:10.0.0.0/104"})
	want := []string{"10.0.0.1/32", "10.0.0.0/8", "2001:db8::1/128", "10.0.0.0/8"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}

func TestParseTrustedIPs(t *testing.T) {
	// Traefik turns a string into a list by splitting it on commas.
	fromString := func(s string) []string { return strings.Split(s, ",") }

	tests := []struct {
		name    string
		entries []string
		want    []string
		wantErr bool
	}{
		{"list", []string{"10.0.0.0/8", "2001:db8::/32"}, []string{"10.0.0.0/8", "2001:db8::/32"}, false},
		{"one per line, CRLF and trailing newline", fromString("10.0.0.0/8\r\n2001:db8::/32\r\n"), []string{"10.0.0.0/8", "2001:db8::/32"}, false},
		{"commas and spaces", fromString("10.0.0.0/8, 11.0.0.0/8 ,\n 12.0.0.0/8"), []string{"10.0.0.0/8", "11.0.0.0/8", "12.0.0.0/8"}, false},
		{"comments", fromString("# CDN, IPv4 and IPv6\n10.0.0.0/8 # a, b\n\n#11.0.0.0/8\n12.0.0.0/8"), []string{"10.0.0.0/8", "12.0.0.0/8"}, false},
		{"several blocks", []string{"10.0.0.0/8\n11.0.0.0/8", "12.0.0.0/8"}, []string{"10.0.0.0/8", "11.0.0.0/8", "12.0.0.0/8"}, false},
		{"CIDR after a comma in a comment", fromString("# old, 11.0.0.0/8\n10.0.0.0/8"), nil, true},
		{"address after a comma in a comment", fromString("# old, 10.0.0.1\n10.0.0.0/8"), nil, true},
		{"commented entry does not swallow the next", []string{"10.0.0.0/8 # lan", "11.0.0.0/8"}, nil, true},
		{"only comments", fromString("# nothing\n"), nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTrustedIPs(tt.entries)
			if (err != nil) != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, %v; want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
