// VelaRoute Windows adapter based on amneziawg-windows e90531d (MIT).
/* SPDX-License-Identifier: MIT
 *
 * Copyright (C) 2019-2021 WireGuard LLC. All Rights Reserved.
 */

package tunnel

import (
 "os"
 "path/filepath"
	"bytes"
	"log"
	"net"
	"sort"

	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
	"golang.org/x/sys/windows"

	"github.com/amnezia-vpn/amneziawg-windows/v3/conf"
	"github.com/amnezia-vpn/amneziawg-windows/v3/tunnel/firewall"
	"github.com/amnezia-vpn/amneziawg-windows/v3/tunnel/winipcfg"
)

func cleanupAddressesOnDisconnectedInterfaces(family winipcfg.AddressFamily, addresses []net.IPNet) {
	if len(addresses) == 0 {
		return
	}
	includedInAddresses := func(a net.IPNet) bool {
		// TODO: this makes the whole algorithm O(n^2). But we can't stick net.IPNet in a Go hashmap. Bummer!
		for _, addr := range addresses {
			ip := addr.IP
			if ip4 := ip.To4(); ip4 != nil {
				ip = ip4
			}
			mA, _ := addr.Mask.Size()
			mB, _ := a.Mask.Size()
			if bytes.Equal(ip, a.IP) && mA == mB {
				return true
			}
		}
		return false
	}
	interfaces, err := winipcfg.GetAdaptersAddresses(family, winipcfg.GAAFlagDefault)
	if err != nil {
		return
	}
	for _, iface := range interfaces {
		if iface.OperStatus == winipcfg.IfOperStatusUp {
			continue
		}
		for address := iface.FirstUnicastAddress; address != nil; address = address.Next {
			ip := address.Address.IP()
			ipnet := net.IPNet{IP: ip, Mask: net.CIDRMask(int(address.OnLinkPrefixLength), 8*len(ip))}
			if includedInAddresses(ipnet) {
				log.Printf("Cleaning up stale address %s from interface ‘%s’", ipnet.String(), iface.FriendlyName())
				iface.LUID.DeleteIPAddress(ipnet)
			}
		}
	}
}

func configureInterface(family winipcfg.AddressFamily, conf *conf.Config, tun *tun.NativeTun) error {
	luid := winipcfg.LUID(tun.LUID())

	estimatedRouteCount := 0
	for _, peer := range conf.Peers {
		estimatedRouteCount += len(peer.AllowedIPs)
	}
	routes := make([]winipcfg.RouteData, 0, estimatedRouteCount)
	addresses := make([]net.IPNet, len(conf.Interface.Addresses))
	var haveV4Address, haveV6Address bool
	for i, addr := range conf.Interface.Addresses {
		addresses[i] = addr.IPNet()
		if addr.Bits() == 32 {
			haveV4Address = true
		} else if addr.Bits() == 128 {
			haveV6Address = true
		}
	}

	foundDefault4 := false
	foundDefault6 := false
	for _, peer := range conf.Peers {
		for _, allowedip := range peer.AllowedIPs {
			allowedip.MaskSelf()
			if (allowedip.Bits() == 32 && !haveV4Address) || (allowedip.Bits() == 128 && !haveV6Address) {
				continue
			}
			route := winipcfg.RouteData{
				Destination: allowedip.IPNet(),
				Metric:      0,
			}
			if allowedip.Bits() == 32 {
				if allowedip.Cidr == 0 {
					foundDefault4 = true
				}
				route.NextHop = net.IPv4zero
			} else if allowedip.Bits() == 128 {
				if allowedip.Cidr == 0 {
					foundDefault6 = true
				}
				route.NextHop = net.IPv6zero
			}
			for _, dst := range withoutHost(route.Destination, directHost(conf)) {
				route.Destination = dst
				routes = append(routes, route)
			}
		}
	}

	// This LUID belongs to our layer-3 Wintun, not a shared LAN. Configure
	// DAD before assigning addresses so the first packet need not wait for ARP.
	if ipif, e := luid.IPInterface(family); e == nil && ipif.DadTransmits != 0 {
		ipif.DadTransmits = 0
		if e = ipif.Set(); e != nil {
			log.Printf("Could not configure Wintun address readiness: %v", e)
		}
	}
	err := luid.SetIPAddressesForFamily(family, addresses)
	if err == windows.ERROR_OBJECT_ALREADY_EXISTS {
		cleanupAddressesOnDisconnectedInterfaces(family, addresses)
		err = luid.SetIPAddressesForFamily(family, addresses)
	}
	if err != nil {
		return err
	}

	deduplicatedRoutes := make([]*winipcfg.RouteData, 0, len(routes))
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Metric != routes[j].Metric {
			return routes[i].Metric < routes[j].Metric
		}
		if c := bytes.Compare(routes[i].NextHop, routes[j].NextHop); c != 0 {
			return c < 0
		}
		if c := bytes.Compare(routes[i].Destination.IP, routes[j].Destination.IP); c != 0 {
			return c < 0
		}
		if c := bytes.Compare(routes[i].Destination.Mask, routes[j].Destination.Mask); c != 0 {
			return c < 0
		}
		return false
	})
	for i := 0; i < len(routes); i++ {
		if i > 0 && routes[i].Metric == routes[i-1].Metric &&
			bytes.Equal(routes[i].NextHop, routes[i-1].NextHop) &&
			bytes.Equal(routes[i].Destination.IP, routes[i-1].Destination.IP) &&
			bytes.Equal(routes[i].Destination.Mask, routes[i-1].Destination.Mask) {
			continue
		}
		deduplicatedRoutes = append(deduplicatedRoutes, &routes[i])
	}

	if !conf.Interface.TableOff {
		err = luid.SetRoutesForFamily(family, deduplicatedRoutes)
		if err != nil {
			return err
		}
	}

	ipif, err := luid.IPInterface(family)
	if err != nil {
		return err
	}
	if conf.Interface.MTU > 0 {
		ipif.NLMTU = uint32(conf.Interface.MTU)
		tun.ForceMTU(int(ipif.NLMTU))
	}
	if family == windows.AF_INET {
		if foundDefault4 {
			ipif.UseAutomaticMetric = false
			ipif.Metric = 0
		}
	} else if family == windows.AF_INET6 {
		if foundDefault6 {
			ipif.UseAutomaticMetric = false
			ipif.Metric = 0
		}
		ipif.DadTransmits = 0
		ipif.RouterDiscoveryBehavior = winipcfg.RouterDiscoveryDisabled
	}
	err = ipif.Set()
	if err != nil {
		return err
	}

	return luid.SetDNS(family, conf.Interface.DNS, conf.Interface.DNSSearch)
}

func enableFirewall(conf *conf.Config, tun *tun.NativeTun) error {
	doNotRestrict := true
	if len(conf.Peers) == 1 && !conf.Interface.TableOff {
	nextallowedip:
		for _, allowedip := range conf.Peers[0].AllowedIPs {
			if allowedip.Cidr == 0 {
				for _, b := range allowedip.IP {
					if b != 0 {
						continue nextallowedip
					}
				}
				doNotRestrict = false
				break
			}
		}
	}
	log.Println("Enabling firewall rules")
 pf,e:=windows.KnownFolderPath(windows.FOLDERID_ProgramFiles,0);if e!=nil{return e}
 if _,err:=os.Stat(filepath.Join(pf,"VelaRouteAWG","guard.enabled"));err==nil{
  fullIPv4:=false
  if !doNotRestrict {
   for _,p:=range conf.Peers[0].AllowedIPs {
    if p.Cidr==0 && p.IP.To4()!=nil && p.IP.IsUnspecified(){fullIPv4=true;break}
   }
  }
  if !fullIPv4{return os.ErrInvalid}
  return firewall.EnableFirewall(tun.LUID(),false,conf.Interface.DNS)
 }else if !os.IsNotExist(err){return err}
 return firewall.EnableFirewall(tun.LUID(), doNotRestrict, conf.Interface.DNS, directHost(conf))
}

// Only full tunnels. Preserve profile and peer ACL, including the /0 firewall trigger.
func directHost(c *conf.Config) net.IP {
	if len(c.Peers)!=1 {return nil}
	ip := net.ParseIP(c.Peers[0].Endpoint.Host)
	if c.Interface.TableOff || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return nil
	}
	for _, dns := range c.Interface.DNS {
		if ip.Equal(dns) {
			return nil
		}
	}
	for _, p := range c.Peers[0].AllowedIPs {
		if p.Cidr == 0 && (p.IP.To4() != nil) == (ip.To4() != nil) {
			return ip
		}
	}
	return nil
}

// Emit the sibling prefix at each level on the path to the excluded leaf.
func withoutHost(n net.IPNet, ip net.IP) []net.IPNet {
	ones, bits := n.Mask.Size()
	if ip == nil || !n.Contains(ip) {
		return []net.IPNet{n}
	}
	if bits == 32 {
		ip = ip.To4()
	} else {
		ip = ip.To16()
	}
	out := make([]net.IPNet, 0, bits-ones)
	for i := ones; i < bits; i++ {
		mask := net.CIDRMask(i+1, bits)
		sibling := ip.Mask(mask)
		sibling[i/8] ^= 0x80 >> (i % 8)
		out = append(out, net.IPNet{IP: sibling, Mask: mask})
	}
	return out
}
