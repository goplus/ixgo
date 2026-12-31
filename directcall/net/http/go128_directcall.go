// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package http

import (
	q "net/http"

	context "context"
	"github.com/goplus/ixgo/reg"
	io "io"
	fs "io/fs"
	multipart "mime/multipart"
	net "net"
	url "net/url"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("net/http", map[string]reg.DirectCallAdapter{
		"(*Client).CloseIdleConnections":                    method_ptr_Client_CloseIdleConnections,
		"(*ClientConn).Available":                           method_ptr_ClientConn_Available,
		"(*ClientConn).Close":                               method_ptr_ClientConn_Close,
		"(*ClientConn).Err":                                 method_ptr_ClientConn_Err,
		"(*ClientConn).InFlight":                            method_ptr_ClientConn_InFlight,
		"(*ClientConn).Release":                             method_ptr_ClientConn_Release,
		"(*ClientConn).Reserve":                             method_ptr_ClientConn_Reserve,
		"(*ClientConn).SetStateHook":                        method_ptr_ClientConn_SetStateHook,
		"(*ConnState).String":                               method_ptr_ConnState_String,
		"(*Cookie).String":                                  method_ptr_Cookie_String,
		"(*Cookie).Valid":                                   method_ptr_Cookie_Valid,
		"(*CrossOriginProtection).AddInsecureBypassPattern": method_ptr_CrossOriginProtection_AddInsecureBypassPattern,
		"(*CrossOriginProtection).AddTrustedOrigin":         method_ptr_CrossOriginProtection_AddTrustedOrigin,
		"(*CrossOriginProtection).Check":                    method_ptr_CrossOriginProtection_Check,
		"(*CrossOriginProtection).Handler":                  method_ptr_CrossOriginProtection_Handler,
		"(*CrossOriginProtection).SetDenyHandler":           method_ptr_CrossOriginProtection_SetDenyHandler,
		"(*HandlerFunc).ServeHTTP":                          method_ptr_HandlerFunc_ServeHTTP,
		"(*Header).Add":                                     method_ptr_Header_Add,
		"(*Header).Clone":                                   method_ptr_Header_Clone,
		"(*Header).Del":                                     method_ptr_Header_Del,
		"(*Header).Get":                                     method_ptr_Header_Get,
		"(*Header).Set":                                     method_ptr_Header_Set,
		"(*Header).Values":                                  method_ptr_Header_Values,
		"(*Header).Write":                                   method_ptr_Header_Write,
		"(*Header).WriteSubset":                             method_ptr_Header_WriteSubset,
		"(*MaxBytesError).Error":                            method_ptr_MaxBytesError_Error,
		"(*ProtocolError).Error":                            method_ptr_ProtocolError_Error,
		"(*ProtocolError).Is":                               method_ptr_ProtocolError_Is,
		"(*Protocols).HTTP1":                                method_ptr_Protocols_HTTP1,
		"(*Protocols).HTTP2":                                method_ptr_Protocols_HTTP2,
		"(*Protocols).SetHTTP1":                             method_ptr_Protocols_SetHTTP1,
		"(*Protocols).SetHTTP2":                             method_ptr_Protocols_SetHTTP2,
		"(*Protocols).SetUnencryptedHTTP2":                  method_ptr_Protocols_SetUnencryptedHTTP2,
		"(*Protocols).String":                               method_ptr_Protocols_String,
		"(*Protocols).UnencryptedHTTP2":                     method_ptr_Protocols_UnencryptedHTTP2,
		"(*Request).AddCookie":                              method_ptr_Request_AddCookie,
		"(*Request).Clone":                                  method_ptr_Request_Clone,
		"(*Request).Context":                                method_ptr_Request_Context,
		"(*Request).Cookies":                                method_ptr_Request_Cookies,
		"(*Request).CookiesNamed":                           method_ptr_Request_CookiesNamed,
		"(*Request).FormValue":                              method_ptr_Request_FormValue,
		"(*Request).ParseForm":                              method_ptr_Request_ParseForm,
		"(*Request).ParseMultipartForm":                     method_ptr_Request_ParseMultipartForm,
		"(*Request).ParseMultipartFormWithLimits":           method_ptr_Request_ParseMultipartFormWithLimits,
		"(*Request).ParsePostForm":                          method_ptr_Request_ParsePostForm,
		"(*Request).ParsePostFormWithLimits":                method_ptr_Request_ParsePostFormWithLimits,
		"(*Request).ParseQuery":                             method_ptr_Request_ParseQuery,
		"(*Request).ParseQueryWithLimits":                   method_ptr_Request_ParseQueryWithLimits,
		"(*Request).PathValue":                              method_ptr_Request_PathValue,
		"(*Request).PostFormValue":                          method_ptr_Request_PostFormValue,
		"(*Request).ProtoAtLeast":                           method_ptr_Request_ProtoAtLeast,
		"(*Request).QueryValue":                             method_ptr_Request_QueryValue,
		"(*Request).Referer":                                method_ptr_Request_Referer,
		"(*Request).SetBasicAuth":                           method_ptr_Request_SetBasicAuth,
		"(*Request).SetPathValue":                           method_ptr_Request_SetPathValue,
		"(*Request).UserAgent":                              method_ptr_Request_UserAgent,
		"(*Request).WithContext":                            method_ptr_Request_WithContext,
		"(*Request).Write":                                  method_ptr_Request_Write,
		"(*Request).WriteProxy":                             method_ptr_Request_WriteProxy,
		"(*Response).Cookies":                               method_ptr_Response_Cookies,
		"(*Response).ProtoAtLeast":                          method_ptr_Response_ProtoAtLeast,
		"(*Response).Write":                                 method_ptr_Response_Write,
		"(*ResponseController).EnableFullDuplex":            method_ptr_ResponseController_EnableFullDuplex,
		"(*ResponseController).Flush":                       method_ptr_ResponseController_Flush,
		"(*ResponseController).SetReadDeadline":             method_ptr_ResponseController_SetReadDeadline,
		"(*ResponseController).SetWriteDeadline":            method_ptr_ResponseController_SetWriteDeadline,
		"(*ServeMux).Handle":                                method_ptr_ServeMux_Handle,
		"(*ServeMux).HandleFunc":                            method_ptr_ServeMux_HandleFunc,
		"(*ServeMux).ServeHTTP":                             method_ptr_ServeMux_ServeHTTP,
		"(*Server).Close":                                   method_ptr_Server_Close,
		"(*Server).HandleRequest":                           method_ptr_Server_HandleRequest,
		"(*Server).ListenAndServe":                          method_ptr_Server_ListenAndServe,
		"(*Server).ListenAndServeTLS":                       method_ptr_Server_ListenAndServeTLS,
		"(*Server).RegisterOnShutdown":                      method_ptr_Server_RegisterOnShutdown,
		"(*Server).Serve":                                   method_ptr_Server_Serve,
		"(*Server).ServeTLS":                                method_ptr_Server_ServeTLS,
		"(*Server).SetKeepAlivesEnabled":                    method_ptr_Server_SetKeepAlivesEnabled,
		"(*Server).Shutdown":                                method_ptr_Server_Shutdown,
		"(*Transport).CancelRequest":                        method_ptr_Transport_CancelRequest,
		"(*Transport).Clone":                                method_ptr_Transport_Clone,
		"(*Transport).CloseIdleConnections":                 method_ptr_Transport_CloseIdleConnections,
		"(*Transport).RegisterProtocol":                     method_ptr_Transport_RegisterProtocol,
		"(ConnState).String":                                method_ConnState_String,
		"(HandlerFunc).ServeHTTP":                           method_HandlerFunc_ServeHTTP,
		"(Header).Add":                                      method_Header_Add,
		"(Header).Clone":                                    method_Header_Clone,
		"(Header).Del":                                      method_Header_Del,
		"(Header).Get":                                      method_Header_Get,
		"(Header).Set":                                      method_Header_Set,
		"(Header).Values":                                   method_Header_Values,
		"(Header).Write":                                    method_Header_Write,
		"(Header).WriteSubset":                              method_Header_WriteSubset,
		"(Protocols).HTTP1":                                 method_Protocols_HTTP1,
		"(Protocols).HTTP2":                                 method_Protocols_HTTP2,
		"(Protocols).String":                                method_Protocols_String,
		"(Protocols).UnencryptedHTTP2":                      method_Protocols_UnencryptedHTTP2,
		"AllowQuerySemicolons":                              func_AllowQuerySemicolons,
		"CanonicalHeaderKey":                                func_CanonicalHeaderKey,
		"DetectContentType":                                 func_DetectContentType,
		"Error":                                             func_Error,
		"FS":                                                func_FS,
		"FileServer":                                        func_FileServer,
		"FileServerFS":                                      func_FileServerFS,
		"Handle":                                            func_Handle,
		"HandleFunc":                                        func_HandleFunc,
		"ListenAndServe":                                    func_ListenAndServe,
		"ListenAndServeTLS":                                 func_ListenAndServeTLS,
		"MaxBytesHandler":                                   func_MaxBytesHandler,
		"MaxBytesReader":                                    func_MaxBytesReader,
		"NewCrossOriginProtection":                          func_NewCrossOriginProtection,
		"NewFileTransport":                                  func_NewFileTransport,
		"NewFileTransportFS":                                func_NewFileTransportFS,
		"NewResponseController":                             func_NewResponseController,
		"NewServeMux":                                       func_NewServeMux,
		"NotFound":                                          func_NotFound,
		"NotFoundHandler":                                   func_NotFoundHandler,
		"ProxyURL":                                          func_ProxyURL,
		"Redirect":                                          func_Redirect,
		"RedirectHandler":                                   func_RedirectHandler,
		"Serve":                                             func_Serve,
		"ServeContent":                                      func_ServeContent,
		"ServeFile":                                         func_ServeFile,
		"ServeFileFS":                                       func_ServeFileFS,
		"ServeTLS":                                          func_ServeTLS,
		"SetCookie":                                         func_SetCookie,
		"StatusText":                                        func_StatusText,
		"StripPrefix":                                       func_StripPrefix,
		"TimeoutHandler":                                    func_TimeoutHandler,
	})
}

func func_AllowQuerySemicolons(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AllowQuerySemicolons(reg.DirectCallArg[q.Handler](ctx, 0)))
}

func func_CanonicalHeaderKey(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CanonicalHeaderKey(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_Client_CloseIdleConnections(ctx reg.DirectCallContext) {
	(*q.Client).CloseIdleConnections(reg.DirectCallArg[*q.Client](ctx, 0))
}

func method_ptr_ClientConn_Available(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).Available(reg.DirectCallArg[*q.ClientConn](ctx, 0)))
}

func method_ptr_ClientConn_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).Close(reg.DirectCallArg[*q.ClientConn](ctx, 0)))
}

func method_ptr_ClientConn_Err(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).Err(reg.DirectCallArg[*q.ClientConn](ctx, 0)))
}

func method_ptr_ClientConn_InFlight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).InFlight(reg.DirectCallArg[*q.ClientConn](ctx, 0)))
}

func method_ptr_ClientConn_Release(ctx reg.DirectCallContext) {
	(*q.ClientConn).Release(reg.DirectCallArg[*q.ClientConn](ctx, 0))
}

func method_ptr_ClientConn_Reserve(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).Reserve(reg.DirectCallArg[*q.ClientConn](ctx, 0)))
}

func method_ptr_ClientConn_SetStateHook(ctx reg.DirectCallContext) {
	(*q.ClientConn).SetStateHook(reg.DirectCallArg[*q.ClientConn](ctx, 0), reg.DirectCallArg[func(*q.ClientConn)](ctx, 1))
}

func method_ConnState_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConnState.String(reg.DirectCallArg[q.ConnState](ctx, 0)))
}

func method_ptr_ConnState_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ConnState).String(reg.DirectCallArg[*q.ConnState](ctx, 0)))
}

func method_ptr_Cookie_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cookie).String(reg.DirectCallArg[*q.Cookie](ctx, 0)))
}

func method_ptr_Cookie_Valid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cookie).Valid(reg.DirectCallArg[*q.Cookie](ctx, 0)))
}

func method_ptr_CrossOriginProtection_AddInsecureBypassPattern(ctx reg.DirectCallContext) {
	(*q.CrossOriginProtection).AddInsecureBypassPattern(reg.DirectCallArg[*q.CrossOriginProtection](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_CrossOriginProtection_AddTrustedOrigin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CrossOriginProtection).AddTrustedOrigin(reg.DirectCallArg[*q.CrossOriginProtection](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_CrossOriginProtection_Check(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CrossOriginProtection).Check(reg.DirectCallArg[*q.CrossOriginProtection](ctx, 0), reg.DirectCallArg[*q.Request](ctx, 1)))
}

func method_ptr_CrossOriginProtection_Handler(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CrossOriginProtection).Handler(reg.DirectCallArg[*q.CrossOriginProtection](ctx, 0), reg.DirectCallArg[q.Handler](ctx, 1)))
}

func method_ptr_CrossOriginProtection_SetDenyHandler(ctx reg.DirectCallContext) {
	(*q.CrossOriginProtection).SetDenyHandler(reg.DirectCallArg[*q.CrossOriginProtection](ctx, 0), reg.DirectCallArg[q.Handler](ctx, 1))
}

func func_DetectContentType(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DetectContentType(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Error(ctx reg.DirectCallContext) {
	q.Error(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func func_FS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FS(reg.DirectCallArg[fs.FS](ctx, 0)))
}

func func_FileServer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileServer(reg.DirectCallArg[q.FileSystem](ctx, 0)))
}

func func_FileServerFS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileServerFS(reg.DirectCallArg[fs.FS](ctx, 0)))
}

func func_Handle(ctx reg.DirectCallContext) {
	q.Handle(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.Handler](ctx, 1))
}

func func_HandleFunc(ctx reg.DirectCallContext) {
	q.HandleFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(q.ResponseWriter, *q.Request)](ctx, 1))
}

func method_HandlerFunc_ServeHTTP(ctx reg.DirectCallContext) {
	q.HandlerFunc.ServeHTTP(reg.DirectCallArg[q.HandlerFunc](ctx, 0), reg.DirectCallArg[q.ResponseWriter](ctx, 1), reg.DirectCallArg[*q.Request](ctx, 2))
}

func method_ptr_HandlerFunc_ServeHTTP(ctx reg.DirectCallContext) {
	(*q.HandlerFunc).ServeHTTP(reg.DirectCallArg[*q.HandlerFunc](ctx, 0), reg.DirectCallArg[q.ResponseWriter](ctx, 1), reg.DirectCallArg[*q.Request](ctx, 2))
}

func method_Header_Add(ctx reg.DirectCallContext) {
	q.Header.Add(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_Header_Add(ctx reg.DirectCallContext) {
	(*q.Header).Add(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_Header_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Header.Clone(reg.DirectCallArg[q.Header](ctx, 0)))
}

func method_ptr_Header_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Header).Clone(reg.DirectCallArg[*q.Header](ctx, 0)))
}

func method_Header_Del(ctx reg.DirectCallContext) {
	q.Header.Del(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_Header_Del(ctx reg.DirectCallContext) {
	(*q.Header).Del(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_Header_Get(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Header.Get(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Header_Get(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Header).Get(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Header_Set(ctx reg.DirectCallContext) {
	q.Header.Set(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_Header_Set(ctx reg.DirectCallContext) {
	(*q.Header).Set(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_Header_Values(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Header.Values(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Header_Values(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Header).Values(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Header_Write(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Header.Write(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func method_ptr_Header_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Header).Write(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func method_Header_WriteSubset(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Header.WriteSubset(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[map[string]bool](ctx, 2)))
}

func method_ptr_Header_WriteSubset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Header).WriteSubset(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[map[string]bool](ctx, 2)))
}

func func_ListenAndServe(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ListenAndServe(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.Handler](ctx, 1)))
}

func func_ListenAndServeTLS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ListenAndServeTLS(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[q.Handler](ctx, 3)))
}

func method_ptr_MaxBytesError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MaxBytesError).Error(reg.DirectCallArg[*q.MaxBytesError](ctx, 0)))
}

func func_MaxBytesHandler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MaxBytesHandler(reg.DirectCallArg[q.Handler](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_MaxBytesReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MaxBytesReader(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[io.ReadCloser](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func func_NewCrossOriginProtection(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCrossOriginProtection())
}

func func_NewFileTransport(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFileTransport(reg.DirectCallArg[q.FileSystem](ctx, 0)))
}

func func_NewFileTransportFS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFileTransportFS(reg.DirectCallArg[fs.FS](ctx, 0)))
}

func func_NewResponseController(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewResponseController(reg.DirectCallArg[q.ResponseWriter](ctx, 0)))
}

func func_NewServeMux(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewServeMux())
}

func func_NotFound(ctx reg.DirectCallContext) {
	q.NotFound(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[*q.Request](ctx, 1))
}

func func_NotFoundHandler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NotFoundHandler())
}

func method_ptr_ProtocolError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProtocolError).Error(reg.DirectCallArg[*q.ProtocolError](ctx, 0)))
}

func method_ptr_ProtocolError_Is(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProtocolError).Is(reg.DirectCallArg[*q.ProtocolError](ctx, 0), reg.DirectCallArg[error](ctx, 1)))
}

func method_Protocols_HTTP1(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Protocols.HTTP1(reg.DirectCallArg[q.Protocols](ctx, 0)))
}

func method_ptr_Protocols_HTTP1(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Protocols).HTTP1(reg.DirectCallArg[*q.Protocols](ctx, 0)))
}

func method_Protocols_HTTP2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Protocols.HTTP2(reg.DirectCallArg[q.Protocols](ctx, 0)))
}

func method_ptr_Protocols_HTTP2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Protocols).HTTP2(reg.DirectCallArg[*q.Protocols](ctx, 0)))
}

func method_ptr_Protocols_SetHTTP1(ctx reg.DirectCallContext) {
	(*q.Protocols).SetHTTP1(reg.DirectCallArg[*q.Protocols](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_Protocols_SetHTTP2(ctx reg.DirectCallContext) {
	(*q.Protocols).SetHTTP2(reg.DirectCallArg[*q.Protocols](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_Protocols_SetUnencryptedHTTP2(ctx reg.DirectCallContext) {
	(*q.Protocols).SetUnencryptedHTTP2(reg.DirectCallArg[*q.Protocols](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_Protocols_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Protocols.String(reg.DirectCallArg[q.Protocols](ctx, 0)))
}

func method_ptr_Protocols_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Protocols).String(reg.DirectCallArg[*q.Protocols](ctx, 0)))
}

func method_Protocols_UnencryptedHTTP2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Protocols.UnencryptedHTTP2(reg.DirectCallArg[q.Protocols](ctx, 0)))
}

func method_ptr_Protocols_UnencryptedHTTP2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Protocols).UnencryptedHTTP2(reg.DirectCallArg[*q.Protocols](ctx, 0)))
}

func func_ProxyURL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ProxyURL(reg.DirectCallArg[*url.URL](ctx, 0)))
}

func func_Redirect(ctx reg.DirectCallContext) {
	q.Redirect(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[*q.Request](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[int](ctx, 3))
}

func func_RedirectHandler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RedirectHandler(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Request_AddCookie(ctx reg.DirectCallContext) {
	(*q.Request).AddCookie(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[*q.Cookie](ctx, 1))
}

func method_ptr_Request_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).Clone(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1)))
}

func method_ptr_Request_Context(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).Context(reg.DirectCallArg[*q.Request](ctx, 0)))
}

func method_ptr_Request_Cookies(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).Cookies(reg.DirectCallArg[*q.Request](ctx, 0)))
}

func method_ptr_Request_CookiesNamed(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).CookiesNamed(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Request_FormValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).FormValue(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Request_ParseForm(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ParseForm(reg.DirectCallArg[*q.Request](ctx, 0)))
}

func method_ptr_Request_ParseMultipartForm(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ParseMultipartForm(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Request_ParseMultipartFormWithLimits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ParseMultipartFormWithLimits(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[multipart.FormLimits](ctx, 1)))
}

func method_ptr_Request_ParsePostForm(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ParsePostForm(reg.DirectCallArg[*q.Request](ctx, 0)))
}

func method_ptr_Request_ParsePostFormWithLimits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ParsePostFormWithLimits(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[q.PostFormLimits](ctx, 1)))
}

func method_ptr_Request_ParseQuery(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ParseQuery(reg.DirectCallArg[*q.Request](ctx, 0)))
}

func method_ptr_Request_ParseQueryWithLimits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ParseQueryWithLimits(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[url.QueryLimits](ctx, 1)))
}

func method_ptr_Request_PathValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).PathValue(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Request_PostFormValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).PostFormValue(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Request_ProtoAtLeast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).ProtoAtLeast(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Request_QueryValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).QueryValue(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Request_Referer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).Referer(reg.DirectCallArg[*q.Request](ctx, 0)))
}

func method_ptr_Request_SetBasicAuth(ctx reg.DirectCallContext) {
	(*q.Request).SetBasicAuth(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_Request_SetPathValue(ctx reg.DirectCallContext) {
	(*q.Request).SetPathValue(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_Request_UserAgent(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).UserAgent(reg.DirectCallArg[*q.Request](ctx, 0)))
}

func method_ptr_Request_WithContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).WithContext(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1)))
}

func method_ptr_Request_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).Write(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func method_ptr_Request_WriteProxy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Request).WriteProxy(reg.DirectCallArg[*q.Request](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func method_ptr_Response_Cookies(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Response).Cookies(reg.DirectCallArg[*q.Response](ctx, 0)))
}

func method_ptr_Response_ProtoAtLeast(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Response).ProtoAtLeast(reg.DirectCallArg[*q.Response](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Response_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Response).Write(reg.DirectCallArg[*q.Response](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func method_ptr_ResponseController_EnableFullDuplex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ResponseController).EnableFullDuplex(reg.DirectCallArg[*q.ResponseController](ctx, 0)))
}

func method_ptr_ResponseController_Flush(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ResponseController).Flush(reg.DirectCallArg[*q.ResponseController](ctx, 0)))
}

func method_ptr_ResponseController_SetReadDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ResponseController).SetReadDeadline(reg.DirectCallArg[*q.ResponseController](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_ResponseController_SetWriteDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ResponseController).SetWriteDeadline(reg.DirectCallArg[*q.ResponseController](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func func_Serve(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Serve(reg.DirectCallArg[net.Listener](ctx, 0), reg.DirectCallArg[q.Handler](ctx, 1)))
}

func func_ServeContent(ctx reg.DirectCallContext) {
	q.ServeContent(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[*q.Request](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[time.Time](ctx, 3), reg.DirectCallArg[io.ReadSeeker](ctx, 4))
}

func func_ServeFile(ctx reg.DirectCallContext) {
	q.ServeFile(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[*q.Request](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func func_ServeFileFS(ctx reg.DirectCallContext) {
	q.ServeFileFS(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[*q.Request](ctx, 1), reg.DirectCallArg[fs.FS](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func method_ptr_ServeMux_Handle(ctx reg.DirectCallContext) {
	(*q.ServeMux).Handle(reg.DirectCallArg[*q.ServeMux](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[q.Handler](ctx, 2))
}

func method_ptr_ServeMux_HandleFunc(ctx reg.DirectCallContext) {
	(*q.ServeMux).HandleFunc(reg.DirectCallArg[*q.ServeMux](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(q.ResponseWriter, *q.Request)](ctx, 2))
}

func method_ptr_ServeMux_ServeHTTP(ctx reg.DirectCallContext) {
	(*q.ServeMux).ServeHTTP(reg.DirectCallArg[*q.ServeMux](ctx, 0), reg.DirectCallArg[q.ResponseWriter](ctx, 1), reg.DirectCallArg[*q.Request](ctx, 2))
}

func func_ServeTLS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ServeTLS(reg.DirectCallArg[net.Listener](ctx, 0), reg.DirectCallArg[q.Handler](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_Server_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).Close(reg.DirectCallArg[*q.Server](ctx, 0)))
}

func method_ptr_Server_HandleRequest(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).HandleRequest(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[q.ResponseWriter](ctx, 1), reg.DirectCallArg[*q.Request](ctx, 2)))
}

func method_ptr_Server_ListenAndServe(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).ListenAndServe(reg.DirectCallArg[*q.Server](ctx, 0)))
}

func method_ptr_Server_ListenAndServeTLS(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).ListenAndServeTLS(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Server_RegisterOnShutdown(ctx reg.DirectCallContext) {
	(*q.Server).RegisterOnShutdown(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[func()](ctx, 1))
}

func method_ptr_Server_Serve(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).Serve(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[net.Listener](ctx, 1)))
}

func method_ptr_Server_ServeTLS(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).ServeTLS(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[net.Listener](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_Server_SetKeepAlivesEnabled(ctx reg.DirectCallContext) {
	(*q.Server).SetKeepAlivesEnabled(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_Server_Shutdown(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).Shutdown(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1)))
}

func func_SetCookie(ctx reg.DirectCallContext) {
	q.SetCookie(reg.DirectCallArg[q.ResponseWriter](ctx, 0), reg.DirectCallArg[*q.Cookie](ctx, 1))
}

func func_StatusText(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StatusText(reg.DirectCallArg[int](ctx, 0)))
}

func func_StripPrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StripPrefix(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.Handler](ctx, 1)))
}

func func_TimeoutHandler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TimeoutHandler(reg.DirectCallArg[q.Handler](ctx, 0), reg.DirectCallArg[time.Duration](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Transport_CancelRequest(ctx reg.DirectCallContext) {
	(*q.Transport).CancelRequest(reg.DirectCallArg[*q.Transport](ctx, 0), reg.DirectCallArg[*q.Request](ctx, 1))
}

func method_ptr_Transport_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Transport).Clone(reg.DirectCallArg[*q.Transport](ctx, 0)))
}

func method_ptr_Transport_CloseIdleConnections(ctx reg.DirectCallContext) {
	(*q.Transport).CloseIdleConnections(reg.DirectCallArg[*q.Transport](ctx, 0))
}

func method_ptr_Transport_RegisterProtocol(ctx reg.DirectCallContext) {
	(*q.Transport).RegisterProtocol(reg.DirectCallArg[*q.Transport](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[q.RoundTripper](ctx, 2))
}
