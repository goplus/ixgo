// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package net

import (
	q "net"

	"github.com/goplus/ixgo/reg"
	netip "net/netip"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("net", map[string]reg.DirectCallAdapter{
		"(*AddrError).Error":               method_ptr_AddrError_Error,
		"(*AddrError).Temporary":           method_ptr_AddrError_Temporary,
		"(*AddrError).Timeout":             method_ptr_AddrError_Timeout,
		"(*DNSConfigError).Error":          method_ptr_DNSConfigError_Error,
		"(*DNSConfigError).Temporary":      method_ptr_DNSConfigError_Temporary,
		"(*DNSConfigError).Timeout":        method_ptr_DNSConfigError_Timeout,
		"(*DNSConfigError).Unwrap":         method_ptr_DNSConfigError_Unwrap,
		"(*DNSError).Error":                method_ptr_DNSError_Error,
		"(*DNSError).Temporary":            method_ptr_DNSError_Temporary,
		"(*DNSError).Timeout":              method_ptr_DNSError_Timeout,
		"(*DNSError).Unwrap":               method_ptr_DNSError_Unwrap,
		"(*Dialer).MultipathTCP":           method_ptr_Dialer_MultipathTCP,
		"(*Dialer).SetMultipathTCP":        method_ptr_Dialer_SetMultipathTCP,
		"(*Flags).String":                  method_ptr_Flags_String,
		"(*HardwareAddr).String":           method_ptr_HardwareAddr_String,
		"(*HardwareAddr).UnmarshalText":    method_ptr_HardwareAddr_UnmarshalText,
		"(*IP).DefaultMask":                method_ptr_IP_DefaultMask,
		"(*IP).Equal":                      method_ptr_IP_Equal,
		"(*IP).IsGlobalUnicast":            method_ptr_IP_IsGlobalUnicast,
		"(*IP).IsInterfaceLocalMulticast":  method_ptr_IP_IsInterfaceLocalMulticast,
		"(*IP).IsLinkLocalMulticast":       method_ptr_IP_IsLinkLocalMulticast,
		"(*IP).IsLinkLocalUnicast":         method_ptr_IP_IsLinkLocalUnicast,
		"(*IP).IsLoopback":                 method_ptr_IP_IsLoopback,
		"(*IP).IsMulticast":                method_ptr_IP_IsMulticast,
		"(*IP).IsPrivate":                  method_ptr_IP_IsPrivate,
		"(*IP).IsUnspecified":              method_ptr_IP_IsUnspecified,
		"(*IP).Mask":                       method_ptr_IP_Mask,
		"(*IP).String":                     method_ptr_IP_String,
		"(*IP).To16":                       method_ptr_IP_To16,
		"(*IP).To4":                        method_ptr_IP_To4,
		"(*IP).UnmarshalText":              method_ptr_IP_UnmarshalText,
		"(*IPAddr).Network":                method_ptr_IPAddr_Network,
		"(*IPAddr).String":                 method_ptr_IPAddr_String,
		"(*IPMask).String":                 method_ptr_IPMask_String,
		"(*IPMask).UnmarshalText":          method_ptr_IPMask_UnmarshalText,
		"(*IPNet).Contains":                method_ptr_IPNet_Contains,
		"(*IPNet).Network":                 method_ptr_IPNet_Network,
		"(*IPNet).String":                  method_ptr_IPNet_String,
		"(*InvalidAddrError).Error":        method_ptr_InvalidAddrError_Error,
		"(*InvalidAddrError).Temporary":    method_ptr_InvalidAddrError_Temporary,
		"(*InvalidAddrError).Timeout":      method_ptr_InvalidAddrError_Timeout,
		"(*ListenConfig).MultipathTCP":     method_ptr_ListenConfig_MultipathTCP,
		"(*ListenConfig).SetMultipathTCP":  method_ptr_ListenConfig_SetMultipathTCP,
		"(*OpError).Error":                 method_ptr_OpError_Error,
		"(*OpError).Temporary":             method_ptr_OpError_Temporary,
		"(*OpError).Timeout":               method_ptr_OpError_Timeout,
		"(*OpError).Unwrap":                method_ptr_OpError_Unwrap,
		"(*ParseError).Error":              method_ptr_ParseError_Error,
		"(*ParseError).Temporary":          method_ptr_ParseError_Temporary,
		"(*ParseError).Timeout":            method_ptr_ParseError_Timeout,
		"(*TCPAddr).AddrPort":              method_ptr_TCPAddr_AddrPort,
		"(*TCPAddr).Network":               method_ptr_TCPAddr_Network,
		"(*TCPAddr).String":                method_ptr_TCPAddr_String,
		"(*TCPConn).CloseRead":             method_ptr_TCPConn_CloseRead,
		"(*TCPConn).CloseWrite":            method_ptr_TCPConn_CloseWrite,
		"(*TCPConn).SetKeepAlive":          method_ptr_TCPConn_SetKeepAlive,
		"(*TCPConn).SetKeepAliveConfig":    method_ptr_TCPConn_SetKeepAliveConfig,
		"(*TCPConn).SetKeepAlivePeriod":    method_ptr_TCPConn_SetKeepAlivePeriod,
		"(*TCPConn).SetLinger":             method_ptr_TCPConn_SetLinger,
		"(*TCPConn).SetNoDelay":            method_ptr_TCPConn_SetNoDelay,
		"(*TCPListener).Addr":              method_ptr_TCPListener_Addr,
		"(*TCPListener).Close":             method_ptr_TCPListener_Close,
		"(*TCPListener).SetDeadline":       method_ptr_TCPListener_SetDeadline,
		"(*UDPAddr).AddrPort":              method_ptr_UDPAddr_AddrPort,
		"(*UDPAddr).Network":               method_ptr_UDPAddr_Network,
		"(*UDPAddr).String":                method_ptr_UDPAddr_String,
		"(*UnixAddr).Network":              method_ptr_UnixAddr_Network,
		"(*UnixAddr).String":               method_ptr_UnixAddr_String,
		"(*UnixConn).CloseRead":            method_ptr_UnixConn_CloseRead,
		"(*UnixConn).CloseWrite":           method_ptr_UnixConn_CloseWrite,
		"(*UnixListener).Addr":             method_ptr_UnixListener_Addr,
		"(*UnixListener).Close":            method_ptr_UnixListener_Close,
		"(*UnixListener).SetDeadline":      method_ptr_UnixListener_SetDeadline,
		"(*UnixListener).SetUnlinkOnClose": method_ptr_UnixListener_SetUnlinkOnClose,
		"(*UnknownNetworkError).Error":     method_ptr_UnknownNetworkError_Error,
		"(*UnknownNetworkError).Temporary": method_ptr_UnknownNetworkError_Temporary,
		"(*UnknownNetworkError).Timeout":   method_ptr_UnknownNetworkError_Timeout,
		"(Flags).String":                   method_Flags_String,
		"(HardwareAddr).String":            method_HardwareAddr_String,
		"(IP).DefaultMask":                 method_IP_DefaultMask,
		"(IP).Equal":                       method_IP_Equal,
		"(IP).IsGlobalUnicast":             method_IP_IsGlobalUnicast,
		"(IP).IsInterfaceLocalMulticast":   method_IP_IsInterfaceLocalMulticast,
		"(IP).IsLinkLocalMulticast":        method_IP_IsLinkLocalMulticast,
		"(IP).IsLinkLocalUnicast":          method_IP_IsLinkLocalUnicast,
		"(IP).IsLoopback":                  method_IP_IsLoopback,
		"(IP).IsMulticast":                 method_IP_IsMulticast,
		"(IP).IsPrivate":                   method_IP_IsPrivate,
		"(IP).IsUnspecified":               method_IP_IsUnspecified,
		"(IP).Mask":                        method_IP_Mask,
		"(IP).String":                      method_IP_String,
		"(IP).To16":                        method_IP_To16,
		"(IP).To4":                         method_IP_To4,
		"(IPMask).String":                  method_IPMask_String,
		"(InvalidAddrError).Error":         method_InvalidAddrError_Error,
		"(InvalidAddrError).Temporary":     method_InvalidAddrError_Temporary,
		"(InvalidAddrError).Timeout":       method_InvalidAddrError_Timeout,
		"(UnknownNetworkError).Error":      method_UnknownNetworkError_Error,
		"(UnknownNetworkError).Temporary":  method_UnknownNetworkError_Temporary,
		"(UnknownNetworkError).Timeout":    method_UnknownNetworkError_Timeout,
		"CIDRMask":                         func_CIDRMask,
		"IPv4":                             func_IPv4,
		"IPv4Mask":                         func_IPv4Mask,
		"JoinHostPort":                     func_JoinHostPort,
		"ParseIP":                          func_ParseIP,
		"TCPAddrFromAddrPort":              func_TCPAddrFromAddrPort,
		"UDPAddrFromAddrPort":              func_UDPAddrFromAddrPort,
	})
}

func method_ptr_AddrError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrError).Error(reg.DirectCallArg[*q.AddrError](ctx, 0)))
}

func method_ptr_AddrError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrError).Temporary(reg.DirectCallArg[*q.AddrError](ctx, 0)))
}

func method_ptr_AddrError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrError).Timeout(reg.DirectCallArg[*q.AddrError](ctx, 0)))
}

func func_CIDRMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CIDRMask(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_DNSConfigError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSConfigError).Error(reg.DirectCallArg[*q.DNSConfigError](ctx, 0)))
}

func method_ptr_DNSConfigError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSConfigError).Temporary(reg.DirectCallArg[*q.DNSConfigError](ctx, 0)))
}

func method_ptr_DNSConfigError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSConfigError).Timeout(reg.DirectCallArg[*q.DNSConfigError](ctx, 0)))
}

func method_ptr_DNSConfigError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSConfigError).Unwrap(reg.DirectCallArg[*q.DNSConfigError](ctx, 0)))
}

func method_ptr_DNSError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSError).Error(reg.DirectCallArg[*q.DNSError](ctx, 0)))
}

func method_ptr_DNSError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSError).Temporary(reg.DirectCallArg[*q.DNSError](ctx, 0)))
}

func method_ptr_DNSError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSError).Timeout(reg.DirectCallArg[*q.DNSError](ctx, 0)))
}

func method_ptr_DNSError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DNSError).Unwrap(reg.DirectCallArg[*q.DNSError](ctx, 0)))
}

func method_ptr_Dialer_MultipathTCP(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Dialer).MultipathTCP(reg.DirectCallArg[*q.Dialer](ctx, 0)))
}

func method_ptr_Dialer_SetMultipathTCP(ctx reg.DirectCallContext) {
	(*q.Dialer).SetMultipathTCP(reg.DirectCallArg[*q.Dialer](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_Flags_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Flags.String(reg.DirectCallArg[q.Flags](ctx, 0)))
}

func method_ptr_Flags_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Flags).String(reg.DirectCallArg[*q.Flags](ctx, 0)))
}

func method_HardwareAddr_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HardwareAddr.String(reg.DirectCallArg[q.HardwareAddr](ctx, 0)))
}

func method_ptr_HardwareAddr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.HardwareAddr).String(reg.DirectCallArg[*q.HardwareAddr](ctx, 0)))
}

func method_ptr_HardwareAddr_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.HardwareAddr).UnmarshalText(reg.DirectCallArg[*q.HardwareAddr](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_IP_DefaultMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.DefaultMask(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_DefaultMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).DefaultMask(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.Equal(reg.DirectCallArg[q.IP](ctx, 0), reg.DirectCallArg[q.IP](ctx, 1)))
}

func method_ptr_IP_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).Equal(reg.DirectCallArg[*q.IP](ctx, 0), reg.DirectCallArg[q.IP](ctx, 1)))
}

func method_IP_IsGlobalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsGlobalUnicast(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsGlobalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsGlobalUnicast(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_IsInterfaceLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsInterfaceLocalMulticast(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsInterfaceLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsInterfaceLocalMulticast(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_IsLinkLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsLinkLocalMulticast(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsLinkLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsLinkLocalMulticast(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_IsLinkLocalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsLinkLocalUnicast(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsLinkLocalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsLinkLocalUnicast(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_IsLoopback(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsLoopback(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsLoopback(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsLoopback(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_IsMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsMulticast(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsMulticast(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_IsPrivate(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsPrivate(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsPrivate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsPrivate(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_IsUnspecified(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.IsUnspecified(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_IsUnspecified(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).IsUnspecified(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_Mask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.Mask(reg.DirectCallArg[q.IP](ctx, 0), reg.DirectCallArg[q.IPMask](ctx, 1)))
}

func method_ptr_IP_Mask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).Mask(reg.DirectCallArg[*q.IP](ctx, 0), reg.DirectCallArg[q.IPMask](ctx, 1)))
}

func method_IP_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.String(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).String(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_To16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.To16(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_To16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).To16(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_IP_To4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IP.To4(reg.DirectCallArg[q.IP](ctx, 0)))
}

func method_ptr_IP_To4(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).To4(reg.DirectCallArg[*q.IP](ctx, 0)))
}

func method_ptr_IP_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IP).UnmarshalText(reg.DirectCallArg[*q.IP](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_IPAddr_Network(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IPAddr).Network(reg.DirectCallArg[*q.IPAddr](ctx, 0)))
}

func method_ptr_IPAddr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IPAddr).String(reg.DirectCallArg[*q.IPAddr](ctx, 0)))
}

func method_IPMask_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPMask.String(reg.DirectCallArg[q.IPMask](ctx, 0)))
}

func method_ptr_IPMask_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IPMask).String(reg.DirectCallArg[*q.IPMask](ctx, 0)))
}

func method_ptr_IPMask_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IPMask).UnmarshalText(reg.DirectCallArg[*q.IPMask](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_IPNet_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IPNet).Contains(reg.DirectCallArg[*q.IPNet](ctx, 0), reg.DirectCallArg[q.IP](ctx, 1)))
}

func method_ptr_IPNet_Network(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IPNet).Network(reg.DirectCallArg[*q.IPNet](ctx, 0)))
}

func method_ptr_IPNet_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IPNet).String(reg.DirectCallArg[*q.IPNet](ctx, 0)))
}

func func_IPv4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPv4(reg.DirectCallArg[byte](ctx, 0), reg.DirectCallArg[byte](ctx, 1), reg.DirectCallArg[byte](ctx, 2), reg.DirectCallArg[byte](ctx, 3)))
}

func func_IPv4Mask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPv4Mask(reg.DirectCallArg[byte](ctx, 0), reg.DirectCallArg[byte](ctx, 1), reg.DirectCallArg[byte](ctx, 2), reg.DirectCallArg[byte](ctx, 3)))
}

func method_InvalidAddrError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InvalidAddrError.Error(reg.DirectCallArg[q.InvalidAddrError](ctx, 0)))
}

func method_ptr_InvalidAddrError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InvalidAddrError).Error(reg.DirectCallArg[*q.InvalidAddrError](ctx, 0)))
}

func method_InvalidAddrError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InvalidAddrError.Temporary(reg.DirectCallArg[q.InvalidAddrError](ctx, 0)))
}

func method_ptr_InvalidAddrError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InvalidAddrError).Temporary(reg.DirectCallArg[*q.InvalidAddrError](ctx, 0)))
}

func method_InvalidAddrError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InvalidAddrError.Timeout(reg.DirectCallArg[q.InvalidAddrError](ctx, 0)))
}

func method_ptr_InvalidAddrError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InvalidAddrError).Timeout(reg.DirectCallArg[*q.InvalidAddrError](ctx, 0)))
}

func func_JoinHostPort(ctx reg.DirectCallContext) {
	ctx.SetResult(q.JoinHostPort(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_ListenConfig_MultipathTCP(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ListenConfig).MultipathTCP(reg.DirectCallArg[*q.ListenConfig](ctx, 0)))
}

func method_ptr_ListenConfig_SetMultipathTCP(ctx reg.DirectCallContext) {
	(*q.ListenConfig).SetMultipathTCP(reg.DirectCallArg[*q.ListenConfig](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_OpError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OpError).Error(reg.DirectCallArg[*q.OpError](ctx, 0)))
}

func method_ptr_OpError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OpError).Temporary(reg.DirectCallArg[*q.OpError](ctx, 0)))
}

func method_ptr_OpError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OpError).Timeout(reg.DirectCallArg[*q.OpError](ctx, 0)))
}

func method_ptr_OpError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OpError).Unwrap(reg.DirectCallArg[*q.OpError](ctx, 0)))
}

func method_ptr_ParseError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParseError).Error(reg.DirectCallArg[*q.ParseError](ctx, 0)))
}

func method_ptr_ParseError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParseError).Temporary(reg.DirectCallArg[*q.ParseError](ctx, 0)))
}

func method_ptr_ParseError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParseError).Timeout(reg.DirectCallArg[*q.ParseError](ctx, 0)))
}

func func_ParseIP(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ParseIP(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_TCPAddr_AddrPort(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPAddr).AddrPort(reg.DirectCallArg[*q.TCPAddr](ctx, 0)))
}

func method_ptr_TCPAddr_Network(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPAddr).Network(reg.DirectCallArg[*q.TCPAddr](ctx, 0)))
}

func method_ptr_TCPAddr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPAddr).String(reg.DirectCallArg[*q.TCPAddr](ctx, 0)))
}

func func_TCPAddrFromAddrPort(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TCPAddrFromAddrPort(reg.DirectCallArg[netip.AddrPort](ctx, 0)))
}

func method_ptr_TCPConn_CloseRead(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPConn).CloseRead(reg.DirectCallArg[*q.TCPConn](ctx, 0)))
}

func method_ptr_TCPConn_CloseWrite(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPConn).CloseWrite(reg.DirectCallArg[*q.TCPConn](ctx, 0)))
}

func method_ptr_TCPConn_SetKeepAlive(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPConn).SetKeepAlive(reg.DirectCallArg[*q.TCPConn](ctx, 0), reg.DirectCallArg[bool](ctx, 1)))
}

func method_ptr_TCPConn_SetKeepAliveConfig(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPConn).SetKeepAliveConfig(reg.DirectCallArg[*q.TCPConn](ctx, 0), reg.DirectCallArg[q.KeepAliveConfig](ctx, 1)))
}

func method_ptr_TCPConn_SetKeepAlivePeriod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPConn).SetKeepAlivePeriod(reg.DirectCallArg[*q.TCPConn](ctx, 0), reg.DirectCallArg[time.Duration](ctx, 1)))
}

func method_ptr_TCPConn_SetLinger(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPConn).SetLinger(reg.DirectCallArg[*q.TCPConn](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_TCPConn_SetNoDelay(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPConn).SetNoDelay(reg.DirectCallArg[*q.TCPConn](ctx, 0), reg.DirectCallArg[bool](ctx, 1)))
}

func method_ptr_TCPListener_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPListener).Addr(reg.DirectCallArg[*q.TCPListener](ctx, 0)))
}

func method_ptr_TCPListener_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPListener).Close(reg.DirectCallArg[*q.TCPListener](ctx, 0)))
}

func method_ptr_TCPListener_SetDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TCPListener).SetDeadline(reg.DirectCallArg[*q.TCPListener](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_UDPAddr_AddrPort(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UDPAddr).AddrPort(reg.DirectCallArg[*q.UDPAddr](ctx, 0)))
}

func method_ptr_UDPAddr_Network(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UDPAddr).Network(reg.DirectCallArg[*q.UDPAddr](ctx, 0)))
}

func method_ptr_UDPAddr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UDPAddr).String(reg.DirectCallArg[*q.UDPAddr](ctx, 0)))
}

func func_UDPAddrFromAddrPort(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UDPAddrFromAddrPort(reg.DirectCallArg[netip.AddrPort](ctx, 0)))
}

func method_ptr_UnixAddr_Network(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnixAddr).Network(reg.DirectCallArg[*q.UnixAddr](ctx, 0)))
}

func method_ptr_UnixAddr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnixAddr).String(reg.DirectCallArg[*q.UnixAddr](ctx, 0)))
}

func method_ptr_UnixConn_CloseRead(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnixConn).CloseRead(reg.DirectCallArg[*q.UnixConn](ctx, 0)))
}

func method_ptr_UnixConn_CloseWrite(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnixConn).CloseWrite(reg.DirectCallArg[*q.UnixConn](ctx, 0)))
}

func method_ptr_UnixListener_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnixListener).Addr(reg.DirectCallArg[*q.UnixListener](ctx, 0)))
}

func method_ptr_UnixListener_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnixListener).Close(reg.DirectCallArg[*q.UnixListener](ctx, 0)))
}

func method_ptr_UnixListener_SetDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnixListener).SetDeadline(reg.DirectCallArg[*q.UnixListener](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_UnixListener_SetUnlinkOnClose(ctx reg.DirectCallContext) {
	(*q.UnixListener).SetUnlinkOnClose(reg.DirectCallArg[*q.UnixListener](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_UnknownNetworkError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnknownNetworkError.Error(reg.DirectCallArg[q.UnknownNetworkError](ctx, 0)))
}

func method_ptr_UnknownNetworkError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnknownNetworkError).Error(reg.DirectCallArg[*q.UnknownNetworkError](ctx, 0)))
}

func method_UnknownNetworkError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnknownNetworkError.Temporary(reg.DirectCallArg[q.UnknownNetworkError](ctx, 0)))
}

func method_ptr_UnknownNetworkError_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnknownNetworkError).Temporary(reg.DirectCallArg[*q.UnknownNetworkError](ctx, 0)))
}

func method_UnknownNetworkError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnknownNetworkError.Timeout(reg.DirectCallArg[q.UnknownNetworkError](ctx, 0)))
}

func method_ptr_UnknownNetworkError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnknownNetworkError).Timeout(reg.DirectCallArg[*q.UnknownNetworkError](ctx, 0)))
}
