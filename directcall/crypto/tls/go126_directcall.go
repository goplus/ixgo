// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package tls

import (
	q "crypto/tls"

	context "context"
	"github.com/goplus/ixgo/reg"
	net "net"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("crypto/tls", map[string]reg.DirectCallAdapter{
		"(*AlertError).Error":                           method_ptr_AlertError_Error,
		"(*CertificateRequestInfo).Context":             method_ptr_CertificateRequestInfo_Context,
		"(*CertificateRequestInfo).SupportsCertificate": method_ptr_CertificateRequestInfo_SupportsCertificate,
		"(*CertificateVerificationError).Error":         method_ptr_CertificateVerificationError_Error,
		"(*CertificateVerificationError).Unwrap":        method_ptr_CertificateVerificationError_Unwrap,
		"(*ClientAuthType).String":                      method_ptr_ClientAuthType_String,
		"(*ClientHelloInfo).Context":                    method_ptr_ClientHelloInfo_Context,
		"(*ClientHelloInfo).SupportsCertificate":        method_ptr_ClientHelloInfo_SupportsCertificate,
		"(*Config).BuildNameToCertificate":              method_ptr_Config_BuildNameToCertificate,
		"(*Config).Clone":                               method_ptr_Config_Clone,
		"(*Config).SetSessionTicketKeys":                method_ptr_Config_SetSessionTicketKeys,
		"(*Conn).Close":                                 method_ptr_Conn_Close,
		"(*Conn).CloseWrite":                            method_ptr_Conn_CloseWrite,
		"(*Conn).ConnectionState":                       method_ptr_Conn_ConnectionState,
		"(*Conn).Handshake":                             method_ptr_Conn_Handshake,
		"(*Conn).HandshakeContext":                      method_ptr_Conn_HandshakeContext,
		"(*Conn).LocalAddr":                             method_ptr_Conn_LocalAddr,
		"(*Conn).NetConn":                               method_ptr_Conn_NetConn,
		"(*Conn).OCSPResponse":                          method_ptr_Conn_OCSPResponse,
		"(*Conn).RemoteAddr":                            method_ptr_Conn_RemoteAddr,
		"(*Conn).SetDeadline":                           method_ptr_Conn_SetDeadline,
		"(*Conn).SetReadDeadline":                       method_ptr_Conn_SetReadDeadline,
		"(*Conn).SetWriteDeadline":                      method_ptr_Conn_SetWriteDeadline,
		"(*Conn).VerifyHostname":                        method_ptr_Conn_VerifyHostname,
		"(*CurveID).String":                             method_ptr_CurveID_String,
		"(*ECHRejectionError).Error":                    method_ptr_ECHRejectionError_Error,
		"(*QUICConn).Close":                             method_ptr_QUICConn_Close,
		"(*QUICConn).ConnectionState":                   method_ptr_QUICConn_ConnectionState,
		"(*QUICConn).HandleData":                        method_ptr_QUICConn_HandleData,
		"(*QUICConn).NextEvent":                         method_ptr_QUICConn_NextEvent,
		"(*QUICConn).SendSessionTicket":                 method_ptr_QUICConn_SendSessionTicket,
		"(*QUICConn).SetTransportParameters":            method_ptr_QUICConn_SetTransportParameters,
		"(*QUICConn).Start":                             method_ptr_QUICConn_Start,
		"(*QUICConn).StoreSession":                      method_ptr_QUICConn_StoreSession,
		"(*QUICEncryptionLevel).String":                 method_ptr_QUICEncryptionLevel_String,
		"(*RecordHeaderError).Error":                    method_ptr_RecordHeaderError_Error,
		"(*SignatureScheme).String":                     method_ptr_SignatureScheme_String,
		"(AlertError).Error":                            method_AlertError_Error,
		"(ClientAuthType).String":                       method_ClientAuthType_String,
		"(CurveID).String":                              method_CurveID_String,
		"(QUICEncryptionLevel).String":                  method_QUICEncryptionLevel_String,
		"(RecordHeaderError).Error":                     method_RecordHeaderError_Error,
		"(SignatureScheme).String":                      method_SignatureScheme_String,
		"CipherSuiteName":                               func_CipherSuiteName,
		"CipherSuites":                                  func_CipherSuites,
		"Client":                                        func_Client,
		"InsecureCipherSuites":                          func_InsecureCipherSuites,
		"NewLRUClientSessionCache":                      func_NewLRUClientSessionCache,
		"NewListener":                                   func_NewListener,
		"QUICClient":                                    func_QUICClient,
		"QUICServer":                                    func_QUICServer,
		"Server":                                        func_Server,
		"VersionName":                                   func_VersionName,
	})
}

func method_AlertError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AlertError.Error(reg.DirectCallArg[q.AlertError](ctx, 0)))
}

func method_ptr_AlertError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AlertError).Error(reg.DirectCallArg[*q.AlertError](ctx, 0)))
}

func method_ptr_CertificateRequestInfo_Context(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertificateRequestInfo).Context(reg.DirectCallArg[*q.CertificateRequestInfo](ctx, 0)))
}

func method_ptr_CertificateRequestInfo_SupportsCertificate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertificateRequestInfo).SupportsCertificate(reg.DirectCallArg[*q.CertificateRequestInfo](ctx, 0), reg.DirectCallArg[*q.Certificate](ctx, 1)))
}

func method_ptr_CertificateVerificationError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertificateVerificationError).Error(reg.DirectCallArg[*q.CertificateVerificationError](ctx, 0)))
}

func method_ptr_CertificateVerificationError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CertificateVerificationError).Unwrap(reg.DirectCallArg[*q.CertificateVerificationError](ctx, 0)))
}

func func_CipherSuiteName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CipherSuiteName(reg.DirectCallArg[uint16](ctx, 0)))
}

func func_CipherSuites(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CipherSuites())
}

func func_Client(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Client(reg.DirectCallArg[net.Conn](ctx, 0), reg.DirectCallArg[*q.Config](ctx, 1)))
}

func method_ClientAuthType_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ClientAuthType.String(reg.DirectCallArg[q.ClientAuthType](ctx, 0)))
}

func method_ptr_ClientAuthType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientAuthType).String(reg.DirectCallArg[*q.ClientAuthType](ctx, 0)))
}

func method_ptr_ClientHelloInfo_Context(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientHelloInfo).Context(reg.DirectCallArg[*q.ClientHelloInfo](ctx, 0)))
}

func method_ptr_ClientHelloInfo_SupportsCertificate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientHelloInfo).SupportsCertificate(reg.DirectCallArg[*q.ClientHelloInfo](ctx, 0), reg.DirectCallArg[*q.Certificate](ctx, 1)))
}

func method_ptr_Config_BuildNameToCertificate(ctx reg.DirectCallContext) {
	(*q.Config).BuildNameToCertificate(reg.DirectCallArg[*q.Config](ctx, 0))
}

func method_ptr_Config_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Config).Clone(reg.DirectCallArg[*q.Config](ctx, 0)))
}

func method_ptr_Config_SetSessionTicketKeys(ctx reg.DirectCallContext) {
	(*q.Config).SetSessionTicketKeys(reg.DirectCallArg[*q.Config](ctx, 0), reg.DirectCallArg[[][32]byte](ctx, 1))
}

func method_ptr_Conn_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).Close(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_CloseWrite(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).CloseWrite(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_ConnectionState(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).ConnectionState(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_Handshake(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).Handshake(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_HandshakeContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).HandshakeContext(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1)))
}

func method_ptr_Conn_LocalAddr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).LocalAddr(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_NetConn(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).NetConn(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_OCSPResponse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).OCSPResponse(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_RemoteAddr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).RemoteAddr(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_SetDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).SetDeadline(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_Conn_SetReadDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).SetReadDeadline(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_Conn_SetWriteDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).SetWriteDeadline(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_Conn_VerifyHostname(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).VerifyHostname(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_CurveID_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CurveID.String(reg.DirectCallArg[q.CurveID](ctx, 0)))
}

func method_ptr_CurveID_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CurveID).String(reg.DirectCallArg[*q.CurveID](ctx, 0)))
}

func method_ptr_ECHRejectionError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ECHRejectionError).Error(reg.DirectCallArg[*q.ECHRejectionError](ctx, 0)))
}

func func_InsecureCipherSuites(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InsecureCipherSuites())
}

func func_NewLRUClientSessionCache(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewLRUClientSessionCache(reg.DirectCallArg[int](ctx, 0)))
}

func func_NewListener(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewListener(reg.DirectCallArg[net.Listener](ctx, 0), reg.DirectCallArg[*q.Config](ctx, 1)))
}

func func_QUICClient(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QUICClient(reg.DirectCallArg[*q.QUICConfig](ctx, 0)))
}

func method_ptr_QUICConn_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICConn).Close(reg.DirectCallArg[*q.QUICConn](ctx, 0)))
}

func method_ptr_QUICConn_ConnectionState(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICConn).ConnectionState(reg.DirectCallArg[*q.QUICConn](ctx, 0)))
}

func method_ptr_QUICConn_HandleData(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICConn).HandleData(reg.DirectCallArg[*q.QUICConn](ctx, 0), reg.DirectCallArg[q.QUICEncryptionLevel](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func method_ptr_QUICConn_NextEvent(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICConn).NextEvent(reg.DirectCallArg[*q.QUICConn](ctx, 0)))
}

func method_ptr_QUICConn_SendSessionTicket(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICConn).SendSessionTicket(reg.DirectCallArg[*q.QUICConn](ctx, 0), reg.DirectCallArg[q.QUICSessionTicketOptions](ctx, 1)))
}

func method_ptr_QUICConn_SetTransportParameters(ctx reg.DirectCallContext) {
	(*q.QUICConn).SetTransportParameters(reg.DirectCallArg[*q.QUICConn](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func method_ptr_QUICConn_Start(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICConn).Start(reg.DirectCallArg[*q.QUICConn](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1)))
}

func method_ptr_QUICConn_StoreSession(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICConn).StoreSession(reg.DirectCallArg[*q.QUICConn](ctx, 0), reg.DirectCallArg[*q.SessionState](ctx, 1)))
}

func method_QUICEncryptionLevel_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QUICEncryptionLevel.String(reg.DirectCallArg[q.QUICEncryptionLevel](ctx, 0)))
}

func method_ptr_QUICEncryptionLevel_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QUICEncryptionLevel).String(reg.DirectCallArg[*q.QUICEncryptionLevel](ctx, 0)))
}

func func_QUICServer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QUICServer(reg.DirectCallArg[*q.QUICConfig](ctx, 0)))
}

func method_RecordHeaderError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RecordHeaderError.Error(reg.DirectCallArg[q.RecordHeaderError](ctx, 0)))
}

func method_ptr_RecordHeaderError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RecordHeaderError).Error(reg.DirectCallArg[*q.RecordHeaderError](ctx, 0)))
}

func func_Server(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Server(reg.DirectCallArg[net.Conn](ctx, 0), reg.DirectCallArg[*q.Config](ctx, 1)))
}

func method_SignatureScheme_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SignatureScheme.String(reg.DirectCallArg[q.SignatureScheme](ctx, 0)))
}

func method_ptr_SignatureScheme_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SignatureScheme).String(reg.DirectCallArg[*q.SignatureScheme](ctx, 0)))
}

func func_VersionName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VersionName(reg.DirectCallArg[uint16](ctx, 0)))
}
