#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

for script in sing-box.sh install.sh install-beta.sh src/*.sh; do
    bash -n "$script"
done

# relay_parse_mieru_target 纯 bash 解析 (不依赖 go 与 relay-parser 二进制)
if command -v jq >/dev/null 2>&1; then
    (
        set -euo pipefail
        is_core_dir=$(mktemp -d)
        is_conf_dir=$is_core_dir/conf
        mkdir -p "$is_conf_dir"
        msg() { :; }
        err() { echo "err: $*" >&2; exit 1; }
        . ./src/relay.sh

        assert_mieru() {
            local link=$1 expected=$2 actual expected_json
            relay_target_link=$link
            relay_outbound_json=
            relay_parse_mieru_target
            actual=$(jq -S -c . <<<"$relay_outbound_json")
            expected_json=$(jq -S -c . <<<"$expected")
            [[ $actual == "$expected_json" ]] || {
                echo "mieru parse mismatch: $link" >&2
                echo "  actual:   $actual" >&2
                echo "  expected: $expected_json" >&2
                exit 1
            }
        }

        assert_mieru \
            'mierus://user:m-pass@m.example.com?profile=mieru&port=2999&protocol=TCP' \
            '{"type":"mieru","server":"m.example.com","server_port":2999,"username":"user","password":"m-pass"}'

        assert_mieru \
            'mierus://user:p%2B1@m.example.com:8443?protocol=udp' \
            '{"type":"mieru","server":"m.example.com","server_port":8443,"username":"user","password":"p+1","transport":"UDP"}'

        assert_mieru \
            'mierus://m.example.com:2999?username=u&password=p%40ss&protocol=TCP' \
            '{"type":"mieru","server":"m.example.com","server_port":2999,"username":"u","password":"p@ss"}'

        if (
            relay_target_link='mierus://user:pass@m.example.com?protocol=TCP'
            relay_parse_mieru_target
        ) 2>/dev/null; then
            echo "mieru parse should fail without port" >&2
            exit 1
        fi

        rm -rf "$is_core_dir"
    )
else
    echo "skip relay_parse_mieru_target test: jq not found"
fi

if ! command -v go >/dev/null 2>&1; then
    echo "skip relay-parser build: go not found"
    exit 0
fi

cd cmd/relay-parser
go test ./...
go build -o ../../tmp-relay-parser .

sample='vless://11111111-2222-3333-4444-555555555555@h.example.com:443?security=reality&sni=x.com&fp=chrome&pbk=PBKEY&sid=&spx=%2Fpath&type=tcp#reality'
outbound=$(../../tmp-relay-parser "$sample")

jq -e '
  .type == "vless" and
  .server == "h.example.com" and
  .server_port == 443 and
  .uuid == "11111111-2222-3333-4444-555555555555" and
  .tls.reality.public_key == "PBKEY"
' <<<"$outbound" >/dev/null

hysteria_sample='hysteria://hy-pass@hy.example.com:443?auth=hy-pass&sni=hy.example.com&insecure=1&upmbps=50&downmbps=100#hy'
hysteria_outbound=$(../../tmp-relay-parser "$hysteria_sample")

jq -e '
  .type == "hysteria" and
  .server == "hy.example.com" and
  .server_port == 443 and
  .auth_str == "hy-pass" and
  .up_mbps == 50 and
  .down_mbps == 100
' <<<"$hysteria_outbound" >/dev/null

mieru_sample='mierus://user:m-pass@m.example.com?profile=mieru&port=2999&protocol=TCP'
mieru_outbound=$(../../tmp-relay-parser "$mieru_sample")

jq -e '
  .type == "mieru" and
  .server == "m.example.com" and
  .server_port == 2999 and
  .username == "user" and
  .password == "m-pass"
' <<<"$mieru_outbound" >/dev/null

mieru_udp_sample='mierus://user:m-pass@m.example.com:8443?protocol=udp'
mieru_udp_outbound=$(../../tmp-relay-parser "$mieru_udp_sample")

jq -e '
  .type == "mieru" and
  .server == "m.example.com" and
  .server_port == 8443 and
  .transport == "UDP"
' <<<"$mieru_udp_outbound" >/dev/null

rm -f ../../tmp-relay-parser
