// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package x509

import (
	q "crypto/x509"

	rsa "crypto/rsa"
	pkix "crypto/x509/pkix"
	asn1 "encoding/asn1"
	pem "encoding/pem"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/x509", map[string]reg.DirectCallAdapter{
		"(*CertPool).AddCert":                  method_ptr_CertPool_AddCert,
		"(*CertPool).AddCertWithConstraint":    method_ptr_CertPool_AddCertWithConstraint,
		"(*CertPool).AppendCertsFromPEM":       method_ptr_CertPool_AppendCertsFromPEM,
		"(*CertPool).Clone":                    method_ptr_CertPool_Clone,
		"(*CertPool).Equal":                    method_ptr_CertPool_Equal,
		"(*CertPool).Subjects":                 method_ptr_CertPool_Subjects,
		"(*Certificate).CheckCRLSignature":     method_ptr_Certificate_CheckCRLSignature,
		"(*Certificate).CheckSignature":        method_ptr_Certificate_CheckSignature,
		"(*Certificate).CheckSignatureFrom":    method_ptr_Certificate_CheckSignatureFrom,
		"(*Certificate).Equal":                 method_ptr_Certificate_Equal,
		"(*Certificate).VerifyHostname":        method_ptr_Certificate_VerifyHostname,
		"(*CertificateInvalidError).Error":     method_ptr_CertificateInvalidError_Error,
		"(*CertificateRequest).CheckSignature": method_ptr_CertificateRequest_CheckSignature,
		"(*ConstraintViolationError).Error":    method_ptr_ConstraintViolationError_Error,
		"(*ExtKeyUsage).OID":                   method_ptr_ExtKeyUsage_OID,
		"(*ExtKeyUsage).String":                method_ptr_ExtKeyUsage_String,
		"(*HostnameError).Error":               method_ptr_HostnameError_Error,
		"(*InsecureAlgorithmError).Error":      method_ptr_InsecureAlgorithmError_Error,
		"(*KeyUsage).String":                   method_ptr_KeyUsage_String,
		"(*OID).Equal":                         method_ptr_OID_Equal,
		"(*OID).EqualASN1OID":                  method_ptr_OID_EqualASN1OID,
		"(*OID).String":                        method_ptr_OID_String,
		"(*OID).UnmarshalBinary":               method_ptr_OID_UnmarshalBinary,
		"(*OID).UnmarshalText":                 method_ptr_OID_UnmarshalText,
		"(*PublicKeyAlgorithm).String":         method_ptr_PublicKeyAlgorithm_String,
		"(*RevocationList).CheckSignatureFrom": method_ptr_RevocationList_CheckSignatureFrom,
		"(*SignatureAlgorithm).String":         method_ptr_SignatureAlgorithm_String,
		"(*SystemRootsError).Error":            method_ptr_SystemRootsError_Error,
		"(*SystemRootsError).Unwrap":           method_ptr_SystemRootsError_Unwrap,
		"(*UnhandledCriticalExtension).Error":  method_ptr_UnhandledCriticalExtension_Error,
		"(*UnknownAuthorityError).Error":       method_ptr_UnknownAuthorityError_Error,
		"(CertificateInvalidError).Error":      method_CertificateInvalidError_Error,
		"(ConstraintViolationError).Error":     method_ConstraintViolationError_Error,
		"(ExtKeyUsage).OID":                    method_ExtKeyUsage_OID,
		"(ExtKeyUsage).String":                 method_ExtKeyUsage_String,
		"(HostnameError).Error":                method_HostnameError_Error,
		"(InsecureAlgorithmError).Error":       method_InsecureAlgorithmError_Error,
		"(KeyUsage).String":                    method_KeyUsage_String,
		"(OID).Equal":                          method_OID_Equal,
		"(OID).EqualASN1OID":                   method_OID_EqualASN1OID,
		"(OID).String":                         method_OID_String,
		"(PublicKeyAlgorithm).String":          method_PublicKeyAlgorithm_String,
		"(SignatureAlgorithm).String":          method_SignatureAlgorithm_String,
		"(SystemRootsError).Error":             method_SystemRootsError_Error,
		"(SystemRootsError).Unwrap":            method_SystemRootsError_Unwrap,
		"(UnhandledCriticalExtension).Error":   method_UnhandledCriticalExtension_Error,
		"(UnknownAuthorityError).Error":        method_UnknownAuthorityError_Error,
		"IsEncryptedPEMBlock":                  func_IsEncryptedPEMBlock,
		"MarshalPKCS1PrivateKey":               func_MarshalPKCS1PrivateKey,
		"MarshalPKCS1PublicKey":                func_MarshalPKCS1PublicKey,
		"NewCertPool":                          func_NewCertPool,
		"SetFallbackRoots":                     func_SetFallbackRoots,
	})
}

func method_ptr_CertPool_AddCert(ctx reg.DirectCallContext) {
	(*q.CertPool).AddCert(reg.DirectCallArg[*q.CertPool](ctx, 0), reg.DirectCallArg[*q.Certificate](ctx, 1))
}

func method_ptr_CertPool_AddCertWithConstraint(ctx reg.DirectCallContext) {
	(*q.CertPool).AddCertWithConstraint(reg.DirectCallArg[*q.CertPool](ctx, 0), reg.DirectCallArg[*q.Certificate](ctx, 1), reg.DirectCallArg[func([]*q.Certificate) error](ctx, 2))
}

func method_ptr_CertPool_AppendCertsFromPEM(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertPool).AppendCertsFromPEM(reg.DirectCallArg[*q.CertPool](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_CertPool_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertPool).Clone(reg.DirectCallArg[*q.CertPool](ctx, 0)))
}

func method_ptr_CertPool_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertPool).Equal(reg.DirectCallArg[*q.CertPool](ctx, 0), reg.DirectCallArg[*q.CertPool](ctx, 1)))
}

func method_ptr_CertPool_Subjects(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertPool).Subjects(reg.DirectCallArg[*q.CertPool](ctx, 0)))
}

func method_ptr_Certificate_CheckCRLSignature(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Certificate).CheckCRLSignature(reg.DirectCallArg[*q.Certificate](ctx, 0), reg.DirectCallArg[*pkix.CertificateList](ctx, 1)))
}

func method_ptr_Certificate_CheckSignature(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Certificate).CheckSignature(reg.DirectCallArg[*q.Certificate](ctx, 0), reg.DirectCallArg[q.SignatureAlgorithm](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[[]byte](ctx, 3)))
}

func method_ptr_Certificate_CheckSignatureFrom(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Certificate).CheckSignatureFrom(reg.DirectCallArg[*q.Certificate](ctx, 0), reg.DirectCallArg[*q.Certificate](ctx, 1)))
}

func method_ptr_Certificate_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Certificate).Equal(reg.DirectCallArg[*q.Certificate](ctx, 0), reg.DirectCallArg[*q.Certificate](ctx, 1)))
}

func method_ptr_Certificate_VerifyHostname(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Certificate).VerifyHostname(reg.DirectCallArg[*q.Certificate](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_CertificateInvalidError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CertificateInvalidError.Error(reg.DirectCallArg[q.CertificateInvalidError](ctx, 0)))
}

func method_ptr_CertificateInvalidError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertificateInvalidError).Error(reg.DirectCallArg[*q.CertificateInvalidError](ctx, 0)))
}

func method_ptr_CertificateRequest_CheckSignature(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertificateRequest).CheckSignature(reg.DirectCallArg[*q.CertificateRequest](ctx, 0)))
}

func method_ConstraintViolationError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConstraintViolationError.Error(reg.DirectCallArg[q.ConstraintViolationError](ctx, 0)))
}

func method_ptr_ConstraintViolationError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ConstraintViolationError).Error(reg.DirectCallArg[*q.ConstraintViolationError](ctx, 0)))
}

func method_ExtKeyUsage_OID(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ExtKeyUsage.OID(reg.DirectCallArg[q.ExtKeyUsage](ctx, 0)))
}

func method_ptr_ExtKeyUsage_OID(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ExtKeyUsage).OID(reg.DirectCallArg[*q.ExtKeyUsage](ctx, 0)))
}

func method_ExtKeyUsage_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ExtKeyUsage.String(reg.DirectCallArg[q.ExtKeyUsage](ctx, 0)))
}

func method_ptr_ExtKeyUsage_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ExtKeyUsage).String(reg.DirectCallArg[*q.ExtKeyUsage](ctx, 0)))
}

func method_HostnameError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HostnameError.Error(reg.DirectCallArg[q.HostnameError](ctx, 0)))
}

func method_ptr_HostnameError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.HostnameError).Error(reg.DirectCallArg[*q.HostnameError](ctx, 0)))
}

func method_InsecureAlgorithmError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InsecureAlgorithmError.Error(reg.DirectCallArg[q.InsecureAlgorithmError](ctx, 0)))
}

func method_ptr_InsecureAlgorithmError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InsecureAlgorithmError).Error(reg.DirectCallArg[*q.InsecureAlgorithmError](ctx, 0)))
}

func func_IsEncryptedPEMBlock(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsEncryptedPEMBlock(reg.DirectCallArg[*pem.Block](ctx, 0)))
}

func method_KeyUsage_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.KeyUsage.String(reg.DirectCallArg[q.KeyUsage](ctx, 0)))
}

func method_ptr_KeyUsage_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.KeyUsage).String(reg.DirectCallArg[*q.KeyUsage](ctx, 0)))
}

func func_MarshalPKCS1PrivateKey(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MarshalPKCS1PrivateKey(reg.DirectCallArg[*rsa.PrivateKey](ctx, 0)))
}

func func_MarshalPKCS1PublicKey(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MarshalPKCS1PublicKey(reg.DirectCallArg[*rsa.PublicKey](ctx, 0)))
}

func func_NewCertPool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCertPool())
}

func method_OID_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OID.Equal(reg.DirectCallArg[q.OID](ctx, 0), reg.DirectCallArg[q.OID](ctx, 1)))
}

func method_ptr_OID_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OID).Equal(reg.DirectCallArg[*q.OID](ctx, 0), reg.DirectCallArg[q.OID](ctx, 1)))
}

func method_OID_EqualASN1OID(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OID.EqualASN1OID(reg.DirectCallArg[q.OID](ctx, 0), reg.DirectCallArg[asn1.ObjectIdentifier](ctx, 1)))
}

func method_ptr_OID_EqualASN1OID(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OID).EqualASN1OID(reg.DirectCallArg[*q.OID](ctx, 0), reg.DirectCallArg[asn1.ObjectIdentifier](ctx, 1)))
}

func method_OID_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OID.String(reg.DirectCallArg[q.OID](ctx, 0)))
}

func method_ptr_OID_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OID).String(reg.DirectCallArg[*q.OID](ctx, 0)))
}

func method_ptr_OID_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OID).UnmarshalBinary(reg.DirectCallArg[*q.OID](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_OID_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OID).UnmarshalText(reg.DirectCallArg[*q.OID](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_PublicKeyAlgorithm_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PublicKeyAlgorithm.String(reg.DirectCallArg[q.PublicKeyAlgorithm](ctx, 0)))
}

func method_ptr_PublicKeyAlgorithm_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKeyAlgorithm).String(reg.DirectCallArg[*q.PublicKeyAlgorithm](ctx, 0)))
}

func method_ptr_RevocationList_CheckSignatureFrom(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RevocationList).CheckSignatureFrom(reg.DirectCallArg[*q.RevocationList](ctx, 0), reg.DirectCallArg[*q.Certificate](ctx, 1)))
}

func func_SetFallbackRoots(ctx reg.DirectCallContext) {
	q.SetFallbackRoots(reg.DirectCallArg[*q.CertPool](ctx, 0))
}

func method_SignatureAlgorithm_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SignatureAlgorithm.String(reg.DirectCallArg[q.SignatureAlgorithm](ctx, 0)))
}

func method_ptr_SignatureAlgorithm_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SignatureAlgorithm).String(reg.DirectCallArg[*q.SignatureAlgorithm](ctx, 0)))
}

func method_SystemRootsError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SystemRootsError.Error(reg.DirectCallArg[q.SystemRootsError](ctx, 0)))
}

func method_ptr_SystemRootsError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SystemRootsError).Error(reg.DirectCallArg[*q.SystemRootsError](ctx, 0)))
}

func method_SystemRootsError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SystemRootsError.Unwrap(reg.DirectCallArg[q.SystemRootsError](ctx, 0)))
}

func method_ptr_SystemRootsError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SystemRootsError).Unwrap(reg.DirectCallArg[*q.SystemRootsError](ctx, 0)))
}

func method_UnhandledCriticalExtension_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnhandledCriticalExtension.Error(reg.DirectCallArg[q.UnhandledCriticalExtension](ctx, 0)))
}

func method_ptr_UnhandledCriticalExtension_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnhandledCriticalExtension).Error(reg.DirectCallArg[*q.UnhandledCriticalExtension](ctx, 0)))
}

func method_UnknownAuthorityError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnknownAuthorityError.Error(reg.DirectCallArg[q.UnknownAuthorityError](ctx, 0)))
}

func method_ptr_UnknownAuthorityError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnknownAuthorityError).Error(reg.DirectCallArg[*q.UnknownAuthorityError](ctx, 0)))
}
