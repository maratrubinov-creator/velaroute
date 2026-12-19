package tun
import (
 "fmt"
 tun "github.com/sagernet/sing-tun"
 "go.uber.org/zap"
)
var newVelaStack=tun.NewSystem
func (s *Server) platform(opts *tun.Options,logger *zap.Logger) error {
 if !isIPv6Supported(){opts.Inet6Address=nil}
networkMonitor, err := tun.NewNetworkUpdateMonitor(&singLogger{"tun-monitor", logger})
	if err != nil {
		return fmt.Errorf("failed to create network monitor: %w", err)
	}
	if err := networkMonitor.Start(); err != nil {
		return fmt.Errorf("failed to start network monitor: %w", err)
	}
	s.closers = append(s.closers, networkMonitor)
	interfaceMonitor, err := tun.NewDefaultInterfaceMonitor(networkMonitor, &singLogger{"tun-monitor", logger}, tun.DefaultInterfaceMonitorOptions{
		InterfaceFinder: opts.InterfaceFinder,
	})
	if err != nil {
		return fmt.Errorf("failed to create interface monitor: %w", err)
	}
	if err := interfaceMonitor.Start(); err != nil {
		return fmt.Errorf("failed to start interface monitor: %w", err)
	}
	s.closers = append(s.closers, interfaceMonitor)

	
 opts.InterfaceMonitor=interfaceMonitor
 return nil
}
