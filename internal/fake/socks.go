package fake

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"time"
)

const (
	socksVersion      = 5
	authUserPass      = 2
	authNoAcceptable  = 255
	stallDuration     = 5 * time.Second
	handshakeDeadline = 10 * time.Second
)

type SOCKSConfig struct {
	Backend     string
	RequireAuth bool
	Username    string
	Password    string
	StallHosts  map[string]bool
}

type SOCKSServer struct {
	ln       net.Listener
	cfg      SOCKSConfig
	mu       sync.Mutex
	lastConn string
}

func StartSOCKS(cfg SOCKSConfig) (*SOCKSServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &SOCKSServer{ln: ln, cfg: cfg}
	go s.serve()
	return s, nil
}

func (s *SOCKSServer) Addr() string {
	return s.ln.Addr().String()
}

func (s *SOCKSServer) Close() error {
	return s.ln.Close()
}

func (s *SOCKSServer) LastTarget() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastConn
}

func (s *SOCKSServer) serve() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handle(conn)
	}
}

func (s *SOCKSServer) handle(conn net.Conn) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(handshakeDeadline))
	ver, methods, err := readGreeting(conn)
	if err != nil || ver != socksVersion {
		return
	}
	if s.cfg.RequireAuth {
		if !offers(methods, authUserPass) {
			conn.Write([]byte{socksVersion, authNoAcceptable})
			return
		}
		conn.Write([]byte{socksVersion, authUserPass})
		if !s.readUserPass(conn) {
			return
		}
	} else {
		conn.Write([]byte{socksVersion, 0})
	}
	target, err := readConnectRequest(conn)
	if err != nil {
		return
	}
	s.setLastTarget(target)
	host, _, splitErr := net.SplitHostPort(target)
	if splitErr != nil {
		host = target
	}
	if s.cfg.StallHosts[host] {
		writeReply(conn, 0)
		time.Sleep(stallDuration)
		return
	}
	backend, err := net.Dial("tcp", s.cfg.Backend)
	if err != nil {
		writeReply(conn, 5)
		return
	}
	defer backend.Close()
	writeReply(conn, 0)
	conn.SetDeadline(time.Time{})
	go io.Copy(backend, conn)
	io.Copy(conn, backend)
}

func readGreeting(conn net.Conn) (byte, []byte, error) {
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		return 0, nil, err
	}
	if hdr[1] == 0 {
		return hdr[0], nil, errors.New("empty method list")
	}
	methods := make([]byte, int(hdr[1]))
	if _, err := io.ReadFull(conn, methods); err != nil {
		return hdr[0], nil, err
	}
	return hdr[0], methods, nil
}

func offers(methods []byte, want byte) bool {
	for _, m := range methods {
		if m == want {
			return true
		}
	}
	return false
}

func (s *SOCKSServer) readUserPass(conn net.Conn) bool {
	head := make([]byte, 2)
	if _, err := io.ReadFull(conn, head); err != nil {
		return false
	}
	user := make([]byte, int(head[1]))
	if _, err := io.ReadFull(conn, user); err != nil {
		return false
	}
	plen := make([]byte, 1)
	if _, err := io.ReadFull(conn, plen); err != nil {
		return false
	}
	pass := make([]byte, int(plen[0]))
	if _, err := io.ReadFull(conn, pass); err != nil {
		return false
	}
	if string(user) == s.cfg.Username && string(pass) == s.cfg.Password {
		conn.Write([]byte{1, 0})
		return true
	}
	conn.Write([]byte{1, 1})
	return false
}

func readConnectRequest(conn net.Conn) (string, error) {
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return "", err
	}
	if head[0] != socksVersion || head[1] != 1 {
		return "", errors.New("unsupported socks request")
	}
	var host string
	switch head[3] {
	case 1:
		raw := make([]byte, 4)
		if _, err := io.ReadFull(conn, raw); err != nil {
			return "", err
		}
		host = net.IP(raw).String()
	case 3:
		size := make([]byte, 1)
		if _, err := io.ReadFull(conn, size); err != nil {
			return "", err
		}
		raw := make([]byte, int(size[0]))
		if _, err := io.ReadFull(conn, raw); err != nil {
			return "", err
		}
		host = string(raw)
	case 4:
		raw := make([]byte, 16)
		if _, err := io.ReadFull(conn, raw); err != nil {
			return "", err
		}
		host = net.IP(raw).String()
	default:
		return "", errors.New("unsupported address type")
	}
	port := make([]byte, 2)
	if _, err := io.ReadFull(conn, port); err != nil {
		return "", err
	}
	return net.JoinHostPort(host, strconv.Itoa(int(binary.BigEndian.Uint16(port)))), nil
}

func writeReply(conn net.Conn, rep byte) {
	conn.Write([]byte{socksVersion, rep, 0, 1, 10, 0, 0, 1, 0, 0})
}

func (s *SOCKSServer) setLastTarget(target string) {
	s.mu.Lock()
	s.lastConn = target
	s.mu.Unlock()
}
