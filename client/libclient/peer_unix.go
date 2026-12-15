//go:build darwin || linux

package libclient

import (
	"net"
	"os"
)

// CheckAgentPeer verifies the kernel's account identity on the connected
// socket. A check on the socket pathname alone cannot authenticate a peer.
func CheckAgentPeer(conn net.Conn) error {
	socket, ok := conn.(*net.UnixConn)
	if !ok {
		return os.ErrPermission
	}
	raw, err := socket.SyscallConn()
	if err != nil {
		return err
	}
	var uid uint32
	var peerErr error
	if err := raw.Control(func(fd uintptr) {
		uid, peerErr = socketPeerUID(int(fd))
	}); err != nil {
		return err
	}
	if peerErr != nil {
		return peerErr
	}
	if uid != uint32(os.Geteuid()) {
		return os.ErrPermission
	}
	return nil
}
