package tun
import (
 tun "github.com/sagernet/sing-tun"
 "go.uber.org/zap"
)
// Android owns the interface. Use userspace TCP to avoid routing via the excluded VPN UID.
var newVelaStack=tun.NewGVisor
func (s *Server) platform(opts *tun.Options,_ *zap.Logger) error {
 opts.FileDescriptor=s.FD
 opts.GSO=false
 return nil
}
