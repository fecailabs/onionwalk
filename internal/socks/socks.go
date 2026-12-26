package socks

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"time"
)

const (
	socksVersion   = 5
	authVersion    = 1
	methodNoAuth   = 0x00
	methodUserPass = 0x02
	methodNone     = 0xFF
	cmdConnect     = 0x01
	atypIPv4       = 0x01
	atypDomain     = 0x03
	atypIPv6       = 0x04
)

var replyMessages = map[byte]string{
	1: "general socks server failure",
	2: "connection not allowed by ruleset",
	3: "network unreachable",
	4: "host unreachable",
	5: "connection refused",
	6: "TTL expired",
	7: "command not supported",
	8: "address type not supported",
}

type Dialer struct {
	ProxyAddr string
	Username  string
	Password  string
	Timeout   time.Duration
}

func (d *Dialer) Dial(network, address string) (net.Conn, error) {
	return d.DialContext(context.Background(), network, address)
}

func (d *Dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	timeout := d.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	proxy := d.ProxyAddr
	if proxy == "" {
		proxy = "127.0.0.1:9050"
	}
	var nd net.Dialer
	nd.Timeout = timeout
	conn, err := nd.DialContext(ctx, network, proxy)
	if err != nil {
		return nil, fmt.Errorf("socks5: proxy dial: %w", err)
	}
	if err := d.handshake(conn, address); err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetDeadline(time.Time{})
	return conn, nil
}

func (d *Dialer) handshake(conn net.Conn, address string) error {
	wantAuth := d.Username != "" || d.Password != ""
	methods := []byte{methodNoAuth}
	if wantAuth {
		methods = append(methods, methodUserPass)
	}
	greeting := append([]byte{socksVersion, byte(len(methods))}, methods...)
	if _, err := conn.Write(greeting); err != nil {
		return fmt.Errorf("socks5: send greeting: %w", err)
	}
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		return fmt.Errorf("socks5: read greeting reply: %w", err)
	}
	if hdr[0] != socksVersion {
		return fmt.Errorf("socks5: unexpected protocol version %d", hdr[0])
	}
	switch hdr[1] {
	case methodNoAuth:
	case methodUserPass:
		if !wantAuth {
			return errors.New("socks5: proxy requires username/password authentication")
		}
		if err := d.userPass(conn); err != nil {
			return err
		}
	case methodNone:
		return errors.New("socks5: proxy accepts no supported authentication method")
	default:
		return fmt.Errorf("socks5: proxy selected unsupported method %d", hdr[1])
	}
	return d.connect(conn, address)
}

func (d *Dialer) userPass(conn net.Conn) error {
	if len(d.Username) > 255 || len(d.Password) > 255 {
		return errors.New("socks5: username or password too long")
	}
	buf := make([]byte, 0, 3+len(d.Username)+len(d.Password))
	buf = append(buf, authVersion, byte(len(d.Username)))
	buf = append(buf, d.Username...)
	buf = append(buf, byte(len(d.Password)))
	buf = append(buf, d.Password...)
	if _, err := conn.Write(buf); err != nil {
		return fmt.Errorf("socks5: send auth: %w", err)
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return fmt.Errorf("socks5: read auth reply: %w", err)
	}
	if reply[0] != authVersion {
		return fmt.Errorf("socks5: unexpected auth version %d", reply[0])
	}
	if reply[1] != 0 {
		return errors.New("socks5: authentication failed")
	}
	return nil
}

func (d *Dialer) connect(conn net.Conn, address string) error {
	host, portStr, err := net.SplitHostPort(address)
	if err != nil {
		host = address
		portStr = "80"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 0 || port > 65535 {
		return fmt.Errorf("socks5: invalid port %q", portStr)
	}
	if len(host) > 255 {
		return errors.New("socks5: host name too long")
	}
	req := make([]byte, 0, 7+len(host))
	req = append(req, socksVersion, cmdConnect, 0, atypDomain, byte(len(host)))
	req = append(req, host...)
	req = append(req, byte(port>>8), byte(port&0xff))
	if _, err := conn.Write(req); err != nil {
		return fmt.Errorf("socks5: send connect: %w", err)
	}
	return readReply(conn)
}

func readReply(r io.Reader) error {
	hdr := make([]byte, 4)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return fmt.Errorf("socks5: read connect reply: %w", err)
	}
	if hdr[0] != socksVersion {
		return fmt.Errorf("socks5: unexpected reply version %d", hdr[0])
	}
	if hdr[1] != 0 {
		msg := replyMessages[hdr[1]]
		if msg == "" {
			msg = fmt.Sprintf("unknown reply %d", hdr[1])
		}
		return fmt.Errorf("socks5: connect failed: %s", msg)
	}
	var size int
	switch hdr[3] {
	case atypIPv4:
		size = 4
	case atypIPv6:
		size = 16
	case atypDomain:
		lenByte := make([]byte, 1)
		if _, err := io.ReadFull(r, lenByte); err != nil {
			return fmt.Errorf("socks5: read reply address: %w", err)
		}
		size = int(lenByte[0])
	default:
		return fmt.Errorf("socks5: unsupported reply address type %d", hdr[3])
	}
	rest := make([]byte, size+2)
	if _, err := io.ReadFull(r, rest); err != nil {
		return fmt.Errorf("socks5: read reply address: %w", err)
	}
	return nil
}
