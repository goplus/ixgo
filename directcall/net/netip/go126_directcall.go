// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package netip

import (
	q "net/netip"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("net/netip", map[string]reg.DirectCallAdapter{
		"(*Addr).AppendTo":                  method_ptr_Addr_AppendTo,
		"(*Addr).As16":                      method_ptr_Addr_As16,
		"(*Addr).As4":                       method_ptr_Addr_As4,
		"(*Addr).AsSlice":                   method_ptr_Addr_AsSlice,
		"(*Addr).BitLen":                    method_ptr_Addr_BitLen,
		"(*Addr).Compare":                   method_ptr_Addr_Compare,
		"(*Addr).Is4":                       method_ptr_Addr_Is4,
		"(*Addr).Is4In6":                    method_ptr_Addr_Is4In6,
		"(*Addr).Is6":                       method_ptr_Addr_Is6,
		"(*Addr).IsGlobalUnicast":           method_ptr_Addr_IsGlobalUnicast,
		"(*Addr).IsInterfaceLocalMulticast": method_ptr_Addr_IsInterfaceLocalMulticast,
		"(*Addr).IsLinkLocalMulticast":      method_ptr_Addr_IsLinkLocalMulticast,
		"(*Addr).IsLinkLocalUnicast":        method_ptr_Addr_IsLinkLocalUnicast,
		"(*Addr).IsLoopback":                method_ptr_Addr_IsLoopback,
		"(*Addr).IsMulticast":               method_ptr_Addr_IsMulticast,
		"(*Addr).IsPrivate":                 method_ptr_Addr_IsPrivate,
		"(*Addr).IsUnspecified":             method_ptr_Addr_IsUnspecified,
		"(*Addr).IsValid":                   method_ptr_Addr_IsValid,
		"(*Addr).Less":                      method_ptr_Addr_Less,
		"(*Addr).Next":                      method_ptr_Addr_Next,
		"(*Addr).Prev":                      method_ptr_Addr_Prev,
		"(*Addr).String":                    method_ptr_Addr_String,
		"(*Addr).StringExpanded":            method_ptr_Addr_StringExpanded,
		"(*Addr).Unmap":                     method_ptr_Addr_Unmap,
		"(*Addr).UnmarshalBinary":           method_ptr_Addr_UnmarshalBinary,
		"(*Addr).UnmarshalText":             method_ptr_Addr_UnmarshalText,
		"(*Addr).WithZone":                  method_ptr_Addr_WithZone,
		"(*Addr).Zone":                      method_ptr_Addr_Zone,
		"(*AddrPort).Addr":                  method_ptr_AddrPort_Addr,
		"(*AddrPort).AppendTo":              method_ptr_AddrPort_AppendTo,
		"(*AddrPort).Compare":               method_ptr_AddrPort_Compare,
		"(*AddrPort).IsValid":               method_ptr_AddrPort_IsValid,
		"(*AddrPort).Port":                  method_ptr_AddrPort_Port,
		"(*AddrPort).String":                method_ptr_AddrPort_String,
		"(*AddrPort).UnmarshalBinary":       method_ptr_AddrPort_UnmarshalBinary,
		"(*AddrPort).UnmarshalText":         method_ptr_AddrPort_UnmarshalText,
		"(*Prefix).Addr":                    method_ptr_Prefix_Addr,
		"(*Prefix).AppendTo":                method_ptr_Prefix_AppendTo,
		"(*Prefix).Bits":                    method_ptr_Prefix_Bits,
		"(*Prefix).Compare":                 method_ptr_Prefix_Compare,
		"(*Prefix).Contains":                method_ptr_Prefix_Contains,
		"(*Prefix).IsSingleIP":              method_ptr_Prefix_IsSingleIP,
		"(*Prefix).IsValid":                 method_ptr_Prefix_IsValid,
		"(*Prefix).Masked":                  method_ptr_Prefix_Masked,
		"(*Prefix).Overlaps":                method_ptr_Prefix_Overlaps,
		"(*Prefix).String":                  method_ptr_Prefix_String,
		"(*Prefix).UnmarshalBinary":         method_ptr_Prefix_UnmarshalBinary,
		"(*Prefix).UnmarshalText":           method_ptr_Prefix_UnmarshalText,
		"(Addr).AppendTo":                   method_Addr_AppendTo,
		"(Addr).As16":                       method_Addr_As16,
		"(Addr).As4":                        method_Addr_As4,
		"(Addr).AsSlice":                    method_Addr_AsSlice,
		"(Addr).BitLen":                     method_Addr_BitLen,
		"(Addr).Compare":                    method_Addr_Compare,
		"(Addr).Is4":                        method_Addr_Is4,
		"(Addr).Is4In6":                     method_Addr_Is4In6,
		"(Addr).Is6":                        method_Addr_Is6,
		"(Addr).IsGlobalUnicast":            method_Addr_IsGlobalUnicast,
		"(Addr).IsInterfaceLocalMulticast":  method_Addr_IsInterfaceLocalMulticast,
		"(Addr).IsLinkLocalMulticast":       method_Addr_IsLinkLocalMulticast,
		"(Addr).IsLinkLocalUnicast":         method_Addr_IsLinkLocalUnicast,
		"(Addr).IsLoopback":                 method_Addr_IsLoopback,
		"(Addr).IsMulticast":                method_Addr_IsMulticast,
		"(Addr).IsPrivate":                  method_Addr_IsPrivate,
		"(Addr).IsUnspecified":              method_Addr_IsUnspecified,
		"(Addr).IsValid":                    method_Addr_IsValid,
		"(Addr).Less":                       method_Addr_Less,
		"(Addr).Next":                       method_Addr_Next,
		"(Addr).Prev":                       method_Addr_Prev,
		"(Addr).String":                     method_Addr_String,
		"(Addr).StringExpanded":             method_Addr_StringExpanded,
		"(Addr).Unmap":                      method_Addr_Unmap,
		"(Addr).WithZone":                   method_Addr_WithZone,
		"(Addr).Zone":                       method_Addr_Zone,
		"(AddrPort).Addr":                   method_AddrPort_Addr,
		"(AddrPort).AppendTo":               method_AddrPort_AppendTo,
		"(AddrPort).Compare":                method_AddrPort_Compare,
		"(AddrPort).IsValid":                method_AddrPort_IsValid,
		"(AddrPort).Port":                   method_AddrPort_Port,
		"(AddrPort).String":                 method_AddrPort_String,
		"(Prefix).Addr":                     method_Prefix_Addr,
		"(Prefix).AppendTo":                 method_Prefix_AppendTo,
		"(Prefix).Bits":                     method_Prefix_Bits,
		"(Prefix).Compare":                  method_Prefix_Compare,
		"(Prefix).Contains":                 method_Prefix_Contains,
		"(Prefix).IsSingleIP":               method_Prefix_IsSingleIP,
		"(Prefix).IsValid":                  method_Prefix_IsValid,
		"(Prefix).Masked":                   method_Prefix_Masked,
		"(Prefix).Overlaps":                 method_Prefix_Overlaps,
		"(Prefix).String":                   method_Prefix_String,
		"AddrFrom16":                        func_AddrFrom16,
		"AddrFrom4":                         func_AddrFrom4,
		"AddrPortFrom":                      func_AddrPortFrom,
		"IPv4Unspecified":                   func_IPv4Unspecified,
		"IPv6LinkLocalAllNodes":             func_IPv6LinkLocalAllNodes,
		"IPv6LinkLocalAllRouters":           func_IPv6LinkLocalAllRouters,
		"IPv6Loopback":                      func_IPv6Loopback,
		"IPv6Unspecified":                   func_IPv6Unspecified,
		"MustParseAddr":                     func_MustParseAddr,
		"MustParseAddrPort":                 func_MustParseAddrPort,
		"MustParsePrefix":                   func_MustParsePrefix,
		"PrefixFrom":                        func_PrefixFrom,
	})
}

func method_Addr_AppendTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.AppendTo(reg.DirectCallArg[q.Addr](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Addr_AppendTo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).AppendTo(reg.DirectCallArg[*q.Addr](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_Addr_As16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.As16(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_As16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).As16(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_As4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.As4(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_As4(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).As4(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_AsSlice(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.AsSlice(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_AsSlice(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).AsSlice(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_BitLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.BitLen(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_BitLen(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).BitLen(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Compare(reg.DirectCallArg[q.Addr](ctx, 0), reg.DirectCallArg[q.Addr](ctx, 1)))
}

func method_ptr_Addr_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Compare(reg.DirectCallArg[*q.Addr](ctx, 0), reg.DirectCallArg[q.Addr](ctx, 1)))
}

func method_Addr_Is4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Is4(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_Is4(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Is4(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_Is4In6(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Is4In6(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_Is4In6(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Is4In6(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_Is6(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Is6(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_Is6(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Is6(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsGlobalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsGlobalUnicast(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsGlobalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsGlobalUnicast(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsInterfaceLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsInterfaceLocalMulticast(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsInterfaceLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsInterfaceLocalMulticast(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsLinkLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsLinkLocalMulticast(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsLinkLocalMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsLinkLocalMulticast(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsLinkLocalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsLinkLocalUnicast(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsLinkLocalUnicast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsLinkLocalUnicast(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsLoopback(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsLoopback(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsLoopback(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsLoopback(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsMulticast(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsMulticast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsMulticast(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsPrivate(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsPrivate(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsPrivate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsPrivate(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsUnspecified(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsUnspecified(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsUnspecified(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsUnspecified(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.IsValid(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).IsValid(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Less(reg.DirectCallArg[q.Addr](ctx, 0), reg.DirectCallArg[q.Addr](ctx, 1)))
}

func method_ptr_Addr_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Less(reg.DirectCallArg[*q.Addr](ctx, 0), reg.DirectCallArg[q.Addr](ctx, 1)))
}

func method_Addr_Next(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Next(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Next(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_Prev(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Prev(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_Prev(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Prev(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.String(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).String(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_StringExpanded(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.StringExpanded(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_StringExpanded(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).StringExpanded(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_Addr_Unmap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Unmap(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_Unmap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Unmap(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func method_ptr_Addr_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).UnmarshalBinary(reg.DirectCallArg[*q.Addr](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Addr_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).UnmarshalText(reg.DirectCallArg[*q.Addr](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_Addr_WithZone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.WithZone(reg.DirectCallArg[q.Addr](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Addr_WithZone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).WithZone(reg.DirectCallArg[*q.Addr](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Addr_Zone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Addr.Zone(reg.DirectCallArg[q.Addr](ctx, 0)))
}

func method_ptr_Addr_Zone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Addr).Zone(reg.DirectCallArg[*q.Addr](ctx, 0)))
}

func func_AddrFrom16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrFrom16(reg.DirectCallArg[[16]byte](ctx, 0)))
}

func func_AddrFrom4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrFrom4(reg.DirectCallArg[[4]byte](ctx, 0)))
}

func method_AddrPort_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrPort.Addr(reg.DirectCallArg[q.AddrPort](ctx, 0)))
}

func method_ptr_AddrPort_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).Addr(reg.DirectCallArg[*q.AddrPort](ctx, 0)))
}

func method_AddrPort_AppendTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrPort.AppendTo(reg.DirectCallArg[q.AddrPort](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_AddrPort_AppendTo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).AppendTo(reg.DirectCallArg[*q.AddrPort](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_AddrPort_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrPort.Compare(reg.DirectCallArg[q.AddrPort](ctx, 0), reg.DirectCallArg[q.AddrPort](ctx, 1)))
}

func method_ptr_AddrPort_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).Compare(reg.DirectCallArg[*q.AddrPort](ctx, 0), reg.DirectCallArg[q.AddrPort](ctx, 1)))
}

func method_AddrPort_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrPort.IsValid(reg.DirectCallArg[q.AddrPort](ctx, 0)))
}

func method_ptr_AddrPort_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).IsValid(reg.DirectCallArg[*q.AddrPort](ctx, 0)))
}

func method_AddrPort_Port(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrPort.Port(reg.DirectCallArg[q.AddrPort](ctx, 0)))
}

func method_ptr_AddrPort_Port(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).Port(reg.DirectCallArg[*q.AddrPort](ctx, 0)))
}

func method_AddrPort_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrPort.String(reg.DirectCallArg[q.AddrPort](ctx, 0)))
}

func method_ptr_AddrPort_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).String(reg.DirectCallArg[*q.AddrPort](ctx, 0)))
}

func method_ptr_AddrPort_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).UnmarshalBinary(reg.DirectCallArg[*q.AddrPort](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_AddrPort_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AddrPort).UnmarshalText(reg.DirectCallArg[*q.AddrPort](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_AddrPortFrom(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddrPortFrom(reg.DirectCallArg[q.Addr](ctx, 0), reg.DirectCallArg[uint16](ctx, 1)))
}

func func_IPv4Unspecified(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPv4Unspecified())
}

func func_IPv6LinkLocalAllNodes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPv6LinkLocalAllNodes())
}

func func_IPv6LinkLocalAllRouters(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPv6LinkLocalAllRouters())
}

func func_IPv6Loopback(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPv6Loopback())
}

func func_IPv6Unspecified(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IPv6Unspecified())
}

func func_MustParseAddr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MustParseAddr(reg.DirectCallArg[string](ctx, 0)))
}

func func_MustParseAddrPort(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MustParseAddrPort(reg.DirectCallArg[string](ctx, 0)))
}

func func_MustParsePrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MustParsePrefix(reg.DirectCallArg[string](ctx, 0)))
}

func method_Prefix_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.Addr(reg.DirectCallArg[q.Prefix](ctx, 0)))
}

func method_ptr_Prefix_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).Addr(reg.DirectCallArg[*q.Prefix](ctx, 0)))
}

func method_Prefix_AppendTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.AppendTo(reg.DirectCallArg[q.Prefix](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Prefix_AppendTo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).AppendTo(reg.DirectCallArg[*q.Prefix](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_Prefix_Bits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.Bits(reg.DirectCallArg[q.Prefix](ctx, 0)))
}

func method_ptr_Prefix_Bits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).Bits(reg.DirectCallArg[*q.Prefix](ctx, 0)))
}

func method_Prefix_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.Compare(reg.DirectCallArg[q.Prefix](ctx, 0), reg.DirectCallArg[q.Prefix](ctx, 1)))
}

func method_ptr_Prefix_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).Compare(reg.DirectCallArg[*q.Prefix](ctx, 0), reg.DirectCallArg[q.Prefix](ctx, 1)))
}

func method_Prefix_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.Contains(reg.DirectCallArg[q.Prefix](ctx, 0), reg.DirectCallArg[q.Addr](ctx, 1)))
}

func method_ptr_Prefix_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).Contains(reg.DirectCallArg[*q.Prefix](ctx, 0), reg.DirectCallArg[q.Addr](ctx, 1)))
}

func method_Prefix_IsSingleIP(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.IsSingleIP(reg.DirectCallArg[q.Prefix](ctx, 0)))
}

func method_ptr_Prefix_IsSingleIP(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).IsSingleIP(reg.DirectCallArg[*q.Prefix](ctx, 0)))
}

func method_Prefix_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.IsValid(reg.DirectCallArg[q.Prefix](ctx, 0)))
}

func method_ptr_Prefix_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).IsValid(reg.DirectCallArg[*q.Prefix](ctx, 0)))
}

func method_Prefix_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.Masked(reg.DirectCallArg[q.Prefix](ctx, 0)))
}

func method_ptr_Prefix_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).Masked(reg.DirectCallArg[*q.Prefix](ctx, 0)))
}

func method_Prefix_Overlaps(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.Overlaps(reg.DirectCallArg[q.Prefix](ctx, 0), reg.DirectCallArg[q.Prefix](ctx, 1)))
}

func method_ptr_Prefix_Overlaps(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).Overlaps(reg.DirectCallArg[*q.Prefix](ctx, 0), reg.DirectCallArg[q.Prefix](ctx, 1)))
}

func method_Prefix_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Prefix.String(reg.DirectCallArg[q.Prefix](ctx, 0)))
}

func method_ptr_Prefix_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).String(reg.DirectCallArg[*q.Prefix](ctx, 0)))
}

func method_ptr_Prefix_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).UnmarshalBinary(reg.DirectCallArg[*q.Prefix](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Prefix_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prefix).UnmarshalText(reg.DirectCallArg[*q.Prefix](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_PrefixFrom(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PrefixFrom(reg.DirectCallArg[q.Addr](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}
