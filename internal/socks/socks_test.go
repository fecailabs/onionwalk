package socks

import (
	"bytes"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/fecailabs/onionwalk/internal/fake"
)

func TestHandshakeBytesNoAuth(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	dialer := &Dialer{}
	done := make(chan error, 1)
	go func() {
		done <- dialer.handshake(client, "foo.onion:80")
	}()
	greeting := make([]byte, 3)
	if _, err := io.ReadFull(server, greeting); err != nil {
		t.Fatalf("read greeting: %v", err)
	}
	if !bytes.Equal(greeting, []byte{socksVersion, 1, methodNoAuth}) {
		t.Fatalf("greeting %v, want [5 1 0]", greeting)
	}
	if _, err := server.Write([]byte{socksVersion, methodNoAuth}); err != nil {
		t.Fatalf("write method: %v", err)
	}
	request := make([]byte, 16)
	if _, err := io.ReadFull(server, request); err != nil {
		t.Fatalf("read request: %v", err)
	}
	want := append([]byte{socksVersion, cmdConnect, 0, atypDomain, 9}, []byte("foo.onion")...)
	want = append(want, 0, 80)
	if !bytes.Equal(request, want) {
		t.Fatalf("request %v, want %v", request, want)
	}
	if _, err := server.Write([]byte{socksVersion, 0, 0, 1, 127, 0, 0, 1, 1, 187}); err != nil {
		t.Fatalf("write reply: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("handshake: %v", err)
	}
}

func TestHandshakeBytesUserPass(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	dialer := &Dialer{Username: "walker", Password: "s3cret"}
	done := make(chan error, 1)
	go func() {
		done <- dialer.handshake(client, "a.onion:443")
	}()
	greeting := make([]byte, 4)
	if _, err := io.ReadFull(server, greeting); err != nil {
		t.Fatalf("read greeting: %v", err)
	}
	if !bytes.Equal(greeting, []byte{socksVersion, 2, methodNoAuth, methodUserPass}) {
		t.Fatalf("greeting %v, want [5 2 0 2]", greeting)
	}
	if _, err := server.Write([]byte{socksVersion, methodUserPass}); err != nil {
		t.Fatalf("write method: %v", err)
	}
	auth := make([]byte, 15)
	if _, err := io.ReadFull(server, auth); err != nil {
		t.Fatalf("read auth: %v", err)
	}
	wantAuth := append([]byte{authVersion, 6}, []byte("walker")...)
	wantAuth = append(wantAuth, 6)
	wantAuth = append(wantAuth, []byte("s3cret")...)
	if !bytes.Equal(auth, wantAuth) {
		t.Fatalf("auth %v, want %v", auth, wantAuth)
	}
	if _, err := server.Write([]byte{authVersion, 0}); err != nil {
		t.Fatalf("write auth reply: %v", err)
	}
	request := make([]byte, 14)
	if _, err := io.ReadFull(server, request); err != nil {
		t.Fatalf("read request: %v", err)
	}
	want := append([]byte{socksVersion, cmdConnect, 0, atypDomain, 7}, []byte("a.onion")...)
	want = append(want, 1, 187)
	if !bytes.Equal(request, want) {
		t.Fatalf("request %v, want %v", request, want)
	}
	if _, err := server.Write([]byte{socksVersion, 0, 0, 1, 0, 0, 0, 0, 0, 0}); err != nil {
		t.Fatalf("write reply: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("handshake: %v", err)
	}
}

func TestHandshakeWrongPassword(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	dialer := &Dialer{Username: "walker", Password: "s3cret"}
	done := make(chan error, 1)
	go func() {
		done <- dialer.handshake(client, "a.onion:80")
	}()
	io.ReadFull(server, make([]byte, 4))
	server.Write([]byte{socksVersion, methodUserPass})
	io.ReadFull(server, make([]byte, 15))
	server.Write([]byte{authVersion, 1})
	err := <-done
	if err == nil || !strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("error %v, want authentication failure", err)
	}
}

func TestHandshakeAuthRequiredButNotConfigured(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	dialer := &Dialer{}
	done := make(chan error, 1)
	go func() {
		done <- dialer.handshake(client, "a.onion:80")
	}()
	io.ReadFull(server, make([]byte, 3))
	server.Write([]byte{socksVersion, methodUserPass})
	err := <-done
	if err == nil || !strings.Contains(err.Error(), "requires username/password authentication") {
		t.Fatalf("error %v, want missing credentials note", err)
	}
}

func TestHandshakeNoAcceptableMethod(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	dialer := &Dialer{}
	done := make(chan error, 1)
	go func() {
		done <- dialer.handshake(client, "a.onion:80")
	}()
	io.ReadFull(server, make([]byte, 3))
	server.Write([]byte{socksVersion, methodNone})
	err := <-done
	if err == nil || !strings.Contains(err.Error(), "no supported authentication method") {
		t.Fatalf("error %v, want no acceptable method note", err)
	}
}

func TestReadReplyStatuses(t *testing.T) {
	cases := []struct {
		name    string
		reply   []byte
		wantErr string
	}{
		{"general failure", []byte{5, 1, 0, 1, 0, 0, 0, 0, 0, 0}, "general socks server failure"},
		{"host unreachable", []byte{5, 4, 0, 1, 0, 0, 0, 0, 0, 0}, "host unreachable"},
		{"command not supported", []byte{5, 7, 0, 1, 0, 0, 0, 0, 0, 0}, "command not supported"},
		{"domain success", append(append([]byte{5, 0, 0, 3, 9}, []byte("localhost")...), 1, 187), ""},
		{"ipv6 success", []byte{5, 0, 0, 4, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, ""},
	}
	for _, tc := range cases {
		err := readReply(bytes.NewReader(tc.reply))
		if tc.wantErr == "" {
			if err != nil {
				t.Fatalf("%s: unexpected error %v", tc.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Fatalf("%s: error %v, want it to contain %q", tc.name, err, tc.wantErr)
		}
	}
}

func startTestProxy(t *testing.T, cfg fake.SOCKSConfig) *fake.SOCKSServer {
	t.Helper()
	backend, addr := fake.StartHTTP(fake.Routes())
	t.Cleanup(backend.Close)
	cfg.Backend = addr
	proxy, err := fake.StartSOCKS(cfg)
	if err != nil {
		t.Fatalf("start fake socks proxy: %v", err)
	}
	t.Cleanup(func() { proxy.Close() })
	return proxy
}

func TestDialTunnelEndToEnd(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{})
	dialer := &Dialer{ProxyAddr: proxy.Addr(), Timeout: 5 * time.Second}
	conn, err := dialer.Dial("tcp", "foo.onion:80")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	req := "GET / HTTP/1.1\r\nHost: foo.onion\r\nConnection: close\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatalf("write request: %v", err)
	}
	data, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	body := string(data)
	if !strings.Contains(body, "200 OK") {
		t.Fatalf("response misses status line: %q", body)
	}
	if !strings.Contains(body, "Root Onion") {
		t.Fatalf("response misses fixture body: %q", body)
	}
}

func TestDialUserPassEndToEnd(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{RequireAuth: true, Username: "walker", Password: "s3cret"})
	dialer := &Dialer{ProxyAddr: proxy.Addr(), Username: "walker", Password: "s3cret", Timeout: 5 * time.Second}
	conn, err := dialer.Dial("tcp", "good.onion:80")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	req := "GET / HTTP/1.1\r\nHost: good.onion\r\nConnection: close\r\n\r\n"
	conn.Write([]byte(req))
	data, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if !strings.Contains(string(data), "Good Onion") {
		t.Fatalf("response misses fixture body: %q", string(data))
	}
}

func TestDialWrongPasswordEndToEnd(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{RequireAuth: true, Username: "walker", Password: "s3cret"})
	dialer := &Dialer{ProxyAddr: proxy.Addr(), Username: "walker", Password: "nope", Timeout: 5 * time.Second}
	_, err := dialer.Dial("tcp", "good.onion:80")
	if err == nil {
		t.Fatal("dial succeeded, want authentication failure")
	}
	if !strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("error %v, want authentication failure", err)
	}
}

func TestDialAuthRequiredWithoutCredentials(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{RequireAuth: true, Username: "walker", Password: "s3cret"})
	dialer := &Dialer{ProxyAddr: proxy.Addr(), Timeout: 5 * time.Second}
	_, err := dialer.Dial("tcp", "good.onion:80")
	if err == nil {
		t.Fatal("dial succeeded, want missing credentials error")
	}
	if !strings.Contains(err.Error(), "no supported authentication method") {
		t.Fatalf("error %v, want no acceptable method note", err)
	}
}

func TestDialDefaultPort(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{})
	dialer := &Dialer{ProxyAddr: proxy.Addr(), Timeout: 5 * time.Second}
	conn, err := dialer.Dial("tcp", "foo.onion")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	conn.Close()
	if got := proxy.LastTarget(); got != "foo.onion:80" {
		t.Fatalf("proxy saw target %q, want foo.onion:80", got)
	}
}

func TestDialUnreachableProxy(t *testing.T) {
	dialer := &Dialer{ProxyAddr: "127.0.0.1:1", Timeout: 2 * time.Second}
	_, err := dialer.DialContext(context.Background(), "tcp", "foo.onion:80")
	if err == nil {
		t.Fatal("dial succeeded against closed proxy port")
	}
	if !strings.Contains(err.Error(), "socks5: proxy dial") {
		t.Fatalf("error %v, want proxy dial note", err)
	}
}
