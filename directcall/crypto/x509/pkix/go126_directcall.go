// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package pkix

import (
	q "crypto/x509/pkix"

	"github.com/goplus/ixgo/reg"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("crypto/x509/pkix", map[string]reg.DirectCallAdapter{
		"(*CertificateList).HasExpired": method_ptr_CertificateList_HasExpired,
		"(*Name).FillFromRDNSequence":   method_ptr_Name_FillFromRDNSequence,
		"(*Name).String":                method_ptr_Name_String,
		"(*Name).ToRDNSequence":         method_ptr_Name_ToRDNSequence,
		"(*RDNSequence).String":         method_ptr_RDNSequence_String,
		"(Name).String":                 method_Name_String,
		"(Name).ToRDNSequence":          method_Name_ToRDNSequence,
		"(RDNSequence).String":          method_RDNSequence_String,
	})
}

func method_ptr_CertificateList_HasExpired(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertificateList).HasExpired(reg.DirectCallArg[*q.CertificateList](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_Name_FillFromRDNSequence(ctx reg.DirectCallContext) {
	(*q.Name).FillFromRDNSequence(reg.DirectCallArg[*q.Name](ctx, 0), reg.DirectCallArg[*q.RDNSequence](ctx, 1))
}

func method_Name_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Name.String(reg.DirectCallArg[q.Name](ctx, 0)))
}

func method_ptr_Name_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Name).String(reg.DirectCallArg[*q.Name](ctx, 0)))
}

func method_Name_ToRDNSequence(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Name.ToRDNSequence(reg.DirectCallArg[q.Name](ctx, 0)))
}

func method_ptr_Name_ToRDNSequence(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Name).ToRDNSequence(reg.DirectCallArg[*q.Name](ctx, 0)))
}

func method_RDNSequence_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RDNSequence.String(reg.DirectCallArg[q.RDNSequence](ctx, 0)))
}

func method_ptr_RDNSequence_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RDNSequence).String(reg.DirectCallArg[*q.RDNSequence](ctx, 0)))
}
