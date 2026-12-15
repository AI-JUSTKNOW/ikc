package core

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net"
	"regexp"
	"strings"

	proto "github.com/foks-proj/go-foks/proto/lib"
)

// ServerProfile is the public client.json emitted by a self-hosted server.
// Keep this independent of local client configuration and private server state.
type ServerProfile struct {
	Hosts struct {
		Probe proto.TCPAddr `json:"probe"`
	} `json:"hosts"`
	Roots []string `json:"probe_root_CAs"`
}

func NewServerProfile(probe proto.TCPAddr, roots []string) ServerProfile {
	p := ServerProfile{Roots: roots}
	p.Hosts.Probe = probe
	return p
}

var serverDNSLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func ValidServerHostname(name string) bool {
	if len(name) > 253 || net.ParseIP(name) != nil {
		return false
	}
	for _, component := range strings.Split(name, ".") {
		if !serverDNSLabel.MatchString(component) {
			return false
		}
	}
	return true
}

// The general client configuration also accepts local CA file paths. Profiles
// shared by an operator can only contain inline certificates or system trust.
func (p ServerProfile) ValidateRoots() error {
	if len(p.Roots) == 0 {
		return errors.New("missing discovery roots")
	}
	for _, root := range p.Roots {
		if root == "-" && len(p.Roots) == 1 {
			continue
		}
		block, rest := pem.Decode([]byte(root))
		if block == nil || len(rest) > 0 || root != string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: block.Bytes})) {
			return errors.New("expected a single public certificate per discovery root")
		}
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			return errors.New("invalid discovery root")
		}
	}
	return nil
}

// PublicServices returns the five public addresses in the pilot's ten-port
// layout. The client checks the signed service map against these addresses.
func (p ServerProfile) PublicServices() (proto.PublicServices, error) {
	var zero proto.PublicServices
	host, port, err := p.Hosts.Probe.Split()
	if err != nil || port == nil || *port == 0 || *port > 65526 ||
		!ValidServerHostname(string(host)) || proto.NewTCPAddr(host, *port) != p.Hosts.Probe {
		return zero, errors.New("invalid discovery host or port")
	}
	if err := p.ValidateRoots(); err != nil {
		return zero, err
	}
	at := func(offset proto.Port) proto.TCPAddr { return proto.NewTCPAddr(host, *port+offset) }
	return proto.PublicServices{
		Probe: at(0), Reg: at(1), User: at(2), KvStore: at(3), MerkleQuery: at(4),
	}, nil
}
