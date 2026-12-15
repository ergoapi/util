// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exnet

import (
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cockroachdb/errors"

	"github.com/docker/go-connections/nat"
)

// LocalIP 获取本机 ip
// 获取第一个非 loopback ip
func LocalIP() (net.IP, error) {
	tables, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	for _, t := range tables {
		addrs, err := t.Addrs()
		if err != nil {
			return nil, err
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok || ipnet.IP.IsLoopback() {
				continue
			}
			if v4 := ipnet.IP.To4(); v4 != nil {
				return v4, nil
			}
		}
	}
	return nil, errors.New("cannot find local IP address")
}

// Lists 获取已启用网卡的地址。
func Lists() (*[]net.Addr, error) {
	tables, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var allAddrs []net.Addr
	for _, iface := range tables {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		if addrs, err := iface.Addrs(); err == nil {
			allAddrs = append(allAddrs, addrs...)
		}
	}
	return &allAddrs, nil
}

// LocalIPs 获取本机非loopback ip
func LocalIPs() (addr []string) {
	tables, err := net.Interfaces()
	if err != nil {
		return nil
	}

	for _, t := range tables {
		addrs, err := t.Addrs()
		if err != nil {
			return nil
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok || ipnet.IP.IsLoopback() {
				continue
			}
			if v4 := ipnet.IP.To4(); v4 != nil {
				addr = append(addr, v4.String())
			}
		}
	}
	return addr
}

// GetMacAddrs 获取本机的Mac网卡地址列表.
func GetMacAddrs() (macAddrs []string) {
	netInterfaces, _ := net.Interfaces()
	if len(netInterfaces) > 0 {
		for _, netInterface := range netInterfaces {
			macAddr := netInterface.HardwareAddr.String()
			if len(macAddr) == 0 {
				continue
			}
			macAddrs = append(macAddrs, macAddr)
		}
	}
	return
}

// Deprecated: 请使用 Lists。
func IsLocalHostAddrs() (*[]net.Addr, error) {
	return Lists()
}

// GetFreePort 获取空闲端口
func GetFreePort() int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	return port
}

// IsPrivateIP 私网ip
func IsPrivateIP(str string) (bool, error) {
	ip := net.ParseIP(str)
	if ip == nil {
		return false, errors.New("str is not valid ip")
	}
	return IsPrivateNetIP(ip), nil
}

// IsPrivateNetIP 私网ip
func IsPrivateNetIP(ip net.IP) bool {
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalMulticast() || ip.IsLinkLocalUnicast()
}

// CheckHostPort if a port is available
func CheckHostPort(host string, port int) (status bool, err error) {
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	server, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return false, err
	}
	return true, server.Close()
}

// Check if a port is available
func Check(port int) (status bool, err error) {
	return CheckHostPort("", port)
}

// OutboundIPv2 获取出口IP
func OutboundIPv2() (string, error) {
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://ip.ysicing.net")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.Errorf("outbound IP: %s", resp.Status)
	}
	txt, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return "", err
	}

	ip := strings.TrimSpace(string(txt))

	if !CheckIP(ip) {
		return ip, errors.New(ip + ": not ipv4")
	}

	return ip, nil
}

// GetAddrPort 拆分主机和端口。缺少端口或端口无效时返回 0。
func GetAddrPort(addrPort string) (string, int) {
	host, rawPort, err := net.SplitHostPort(addrPort)
	if err != nil {
		return addrPort, 0
	}
	port, err := strconv.ParseUint(rawPort, 10, 16)
	if err != nil {
		return host, 0
	}
	return host, int(port)
}

func IsLocalIP(ip string, addrs *[]net.Addr) bool {
	for _, address := range *addrs {
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil && ipnet.IP.String() == ip {
			return true
		}
	}
	return false
}

func CheckIP(i string) bool {
	if !strings.Contains(i, ":") {
		return net.ParseIP(i) != nil
	}
	return false
}

// GetIPByHostname 返回主机名对应的 IPv4地址.
func GetIPByHostname(hostname string) (string, error) {
	ips, err := net.LookupIP(hostname)
	if ips != nil {
		for _, v := range ips {
			if v.To4() != nil {
				return v.String(), nil
			}
		}
		return "", nil
	}
	return "", err
}

// GetIpsByDomain 获取互联网域名/主机名对应的 IPv4 地址列表.
func GetIpsByDomain(domain string) ([]string, error) {
	ips, err := net.LookupIP(domain)
	if ips != nil {
		var ipstrs []string
		for _, v := range ips {
			if v.To4() != nil {
				ipstrs = append(ipstrs, v.String())
			}
		}
		return ipstrs, nil
	}
	return nil, err
}

// GetHostByIP 获取指定的IP地址对应的主机名.
func GetHostByIP(ipAddress string) (string, error) {
	names, err := net.LookupAddr(ipAddress)
	if names != nil {
		return strings.TrimRight(names[0], "."), nil
	}
	return "", err
}

var equalHostIPs = map[string]any{
	"":          nil,
	"127.0.0.1": nil,
	"0.0.0.0":   nil,
	"localhost": nil,
}

func IsPortBindingEqual(a, b nat.PortBinding) bool {
	if a.HostPort == b.HostPort {
		if _, ok := equalHostIPs[a.HostIP]; ok {
			if _, ok := equalHostIPs[b.HostIP]; ok {
				return true
			}
		}
	}
	return false
}
