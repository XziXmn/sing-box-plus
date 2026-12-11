package main

import (
	"reflect"
	"testing"
)

func TestParseMieruLink(t *testing.T) {
	tests := []struct {
		name    string
		link    string
		want    map[string]any
		wantErr bool
	}{
		{
			name: "official query port",
			link: "mierus://user:m-pass@m.example.com?profile=mieru&port=2999&protocol=TCP",
			want: map[string]any{
				"type":     "mieru",
				"server":   "m.example.com",
				"port":     2999,
				"username": "user",
				"password": "m-pass",
				"network":  "TCP",
			},
		},
		{
			name: "authority port with udp and escaped password",
			link: "mierus://user:p%2B1@m.example.com:8443?protocol=udp",
			want: map[string]any{
				"type":     "mieru",
				"server":   "m.example.com",
				"port":     8443,
				"username": "user",
				"password": "p+1",
				"network":  "UDP",
			},
		},
		{
			name: "query credentials",
			link: "mierus://m.example.com?port=2999&username=u&password=pw&protocol=UDP",
			want: map[string]any{
				"type":     "mieru",
				"server":   "m.example.com",
				"port":     2999,
				"username": "u",
				"password": "pw",
				"network":  "UDP",
			},
		},
		{
			name: "ipv6 host",
			link: "mierus://user:pass@[2001:db8::1]:2999?protocol=TCP",
			want: map[string]any{
				"type":     "mieru",
				"server":   "2001:db8::1",
				"port":     2999,
				"username": "user",
				"password": "pass",
				"network":  "TCP",
			},
		},
		{
			name:    "missing port",
			link:    "mierus://user:pass@m.example.com?protocol=TCP",
			wantErr: true,
		},
		{
			name:    "invalid port",
			link:    "mierus://user:pass@m.example.com?port=abc",
			wantErr: true,
		},
		{
			name:    "port out of range",
			link:    "mierus://user:pass@m.example.com?port=70000",
			wantErr: true,
		},
		{
			name:    "missing server",
			link:    "mierus://?port=2999",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseMieruLink(test.link)
			if test.wantErr {
				if err == nil {
					t.Fatalf("parseMieruLink(%q) expected error, got %#v", test.link, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseMieruLink(%q) unexpected error: %v", test.link, err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("parseMieruLink(%q) = %#v, want %#v", test.link, got, test.want)
			}
		})
	}
}

func TestMieruOutbound(t *testing.T) {
	tests := []struct {
		name string
		node map[string]any
		want map[string]any
	}{
		{
			name: "tcp keeps default transport",
			node: map[string]any{
				"type":     "mieru",
				"server":   "m.example.com",
				"port":     2999,
				"username": "user",
				"password": "pass",
				"network":  "TCP",
			},
			want: map[string]any{
				"type":        "mieru",
				"tag":         outboundTag,
				"server":      "m.example.com",
				"server_port": 2999,
				"username":    "user",
				"password":    "pass",
			},
		},
		{
			name: "udp writes transport",
			node: map[string]any{
				"type":     "mieru",
				"server":   "m.example.com",
				"port":     2999,
				"username": "user",
				"password": "pass",
				"network":  "UDP",
			},
			want: map[string]any{
				"type":        "mieru",
				"tag":         outboundTag,
				"server":      "m.example.com",
				"server_port": 2999,
				"username":    "user",
				"password":    "pass",
				"transport":   "UDP",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := mieruOutbound(test.node)
			if err != nil {
				t.Fatalf("mieruOutbound(%#v) unexpected error: %v", test.node, err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("mieruOutbound(%#v) = %#v, want %#v", test.node, got, test.want)
			}
		})
	}
}

func TestOutboundFromNodeRejectsUnsupportedType(t *testing.T) {
	if _, err := outboundFromNode(map[string]any{"type": "wireguard"}); err == nil {
		t.Fatal("outboundFromNode(wireguard) expected error, got nil")
	}
}
