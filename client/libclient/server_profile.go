package libclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/foks-proj/go-foks/lib/chains"
	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

// Read a public profile relative to the caller's working directory. It is data,
// never a Jsonnet config file. Do not echo any of its contents on failure.
func readServerProfile(path string) (core.ServerProfile, error) {
	var zero core.ServerProfile
	const limit = 1 << 20
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return zero, errors.New("expected a readable client profile file up to 1 MiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return zero, errors.New("cannot open client profile")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return zero, errors.New("cannot read client profile")
	}
	var profile core.ServerProfile
	if json.Unmarshal(data, &profile) != nil {
		return zero, errors.New("expected a JSON client profile")
	}
	// Match the server's two fields exactly, allowing differences in whitespace.
	// This also rejects duplicates, unknown keys and case-insensitive aliases.
	var compact bytes.Buffer
	expected, err := json.Marshal(profile)
	if err != nil || json.Compact(&compact, data) != nil || !bytes.Equal(compact.Bytes(), expected) {
		return zero, errors.New("use the unmodified client profile from the server")
	}
	return profile, nil
}

// UseServerProfile applies only the public discovery settings to this process.
// Existing local configuration still controls the key store, home and socket.
func (g *GlobalContext) UseServerProfile(path string) (*proto.PublicServices, error) {
	for _, key := range []string{"CONFIG", "HOSTS_PROBE", "HOSTS_BEACON", "PROBE_ROOT_CAS", "DNS_ALIASES"} {
		if os.Getenv(prefixed(key)) != "" {
			return nil, fmt.Errorf("cannot combine --profile with %s", prefixed(key))
		}
	}
	p, err := readServerProfile(path)
	if err != nil {
		return nil, err
	}
	services, err := p.PublicServices()
	if err != nil {
		return nil, fmt.Errorf("invalid client profile: %w", err)
	}
	// Called before Configure, while there are no users or agent connections.
	g.Lock()
	defer g.Unlock()
	g.discovery = chains.NewProfileDiscoveryMgr(&DiscoveryEngine{}, services)
	c := g.cfg
	c.Lock()
	defer c.Unlock()
	c.fl.hosts.probe = string(services.Probe)
	c.fl.probeRootCAs = p.Roots
	c.fl.noConfigCreate = true
	return &services, nil
}
