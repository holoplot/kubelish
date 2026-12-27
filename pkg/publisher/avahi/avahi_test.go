//go:build linux

package avahipublisher

import (
	"reflect"
	"testing"

	"github.com/holoplot/go-avahi"
	"github.com/holoplot/kubelish/pkg/publisher"
)

func TestAvahiProtocol(t *testing.T) {
	for _, tc := range []struct {
		name      string
		protocols publisher.Protocol
		want      int32
		wantErr   bool
	}{
		{
			name:      "ipv4 only",
			protocols: publisher.ProtocolIPv4,
			want:      avahi.ProtoInet,
		},
		{
			name:      "ipv6 only",
			protocols: publisher.ProtocolIPv6,
			want:      avahi.ProtoInet6,
		},
		{
			name:      "both protocols",
			protocols: publisher.ProtocolIPv4 | publisher.ProtocolIPv6,
			want:      avahi.ProtoUnspec,
		},
		{
			name:      "no protocol",
			protocols: 0,
			wantErr:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := avahiProtocol(tc.protocols)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("avahiProtocol(%v) = %d, want error", tc.protocols, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("avahiProtocol(%v) failed: %v", tc.protocols, err)
			}

			if got != tc.want {
				t.Errorf("avahiProtocol(%v) = %d, want %d", tc.protocols, got, tc.want)
			}
		})
	}
}

func TestTxtRecords(t *testing.T) {
	for _, tc := range []struct {
		name string
		txt  string
		want [][]byte
	}{
		{
			name: "empty",
			txt:  "",
			want: [][]byte{},
		},
		{
			name: "single value is kept as it is",
			txt:  "path=/a b, c ",
			want: [][]byte{[]byte("path=/a b, c ")},
		},
		{
			name: "one value per line",
			txt:  "id=0E:0B:29:3F:D5:97\nmd=example\n",
			want: [][]byte{[]byte("id=0E:0B:29:3F:D5:97"), []byte("md=example")},
		},
		{
			name: "blank lines are dropped",
			txt:  "\na=1\n\nb=2\n\n",
			want: [][]byte{[]byte("a=1"), []byte("b=2")},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := txtRecords(tc.txt); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("txtRecords(%q) = %q, want %q", tc.txt, got, tc.want)
			}
		})
	}
}
