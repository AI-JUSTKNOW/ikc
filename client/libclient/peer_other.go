//go:build !darwin && !linux

package libclient

import "net"

// CheckAgentPeer leaves access control to socket permissions on platforms
// where this client has no local peer credential implementation.
func CheckAgentPeer(net.Conn) error { return nil }
