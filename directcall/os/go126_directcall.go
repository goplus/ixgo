// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package os

import (
	q "os"

	"github.com/goplus/ixgo/reg"
	fs "io/fs"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("os", map[string]reg.DirectCallAdapter{
		"(*File).Chdir":              method_ptr_File_Chdir,
		"(*File).Chmod":              method_ptr_File_Chmod,
		"(*File).Chown":              method_ptr_File_Chown,
		"(*File).Close":              method_ptr_File_Close,
		"(*File).Fd":                 method_ptr_File_Fd,
		"(*File).Name":               method_ptr_File_Name,
		"(*File).SetDeadline":        method_ptr_File_SetDeadline,
		"(*File).SetReadDeadline":    method_ptr_File_SetReadDeadline,
		"(*File).SetWriteDeadline":   method_ptr_File_SetWriteDeadline,
		"(*File).Sync":               method_ptr_File_Sync,
		"(*File).Truncate":           method_ptr_File_Truncate,
		"(*LinkError).Error":         method_ptr_LinkError_Error,
		"(*LinkError).Unwrap":        method_ptr_LinkError_Unwrap,
		"(*Process).Kill":            method_ptr_Process_Kill,
		"(*Process).Release":         method_ptr_Process_Release,
		"(*Process).Signal":          method_ptr_Process_Signal,
		"(*Process).WithHandle":      method_ptr_Process_WithHandle,
		"(*ProcessState).ExitCode":   method_ptr_ProcessState_ExitCode,
		"(*ProcessState).Exited":     method_ptr_ProcessState_Exited,
		"(*ProcessState).Pid":        method_ptr_ProcessState_Pid,
		"(*ProcessState).String":     method_ptr_ProcessState_String,
		"(*ProcessState).Success":    method_ptr_ProcessState_Success,
		"(*ProcessState).Sys":        method_ptr_ProcessState_Sys,
		"(*ProcessState).SysUsage":   method_ptr_ProcessState_SysUsage,
		"(*ProcessState).SystemTime": method_ptr_ProcessState_SystemTime,
		"(*ProcessState).UserTime":   method_ptr_ProcessState_UserTime,
		"(*Root).Chmod":              method_ptr_Root_Chmod,
		"(*Root).Chown":              method_ptr_Root_Chown,
		"(*Root).Chtimes":            method_ptr_Root_Chtimes,
		"(*Root).Close":              method_ptr_Root_Close,
		"(*Root).FS":                 method_ptr_Root_FS,
		"(*Root).Lchown":             method_ptr_Root_Lchown,
		"(*Root).Link":               method_ptr_Root_Link,
		"(*Root).Mkdir":              method_ptr_Root_Mkdir,
		"(*Root).MkdirAll":           method_ptr_Root_MkdirAll,
		"(*Root).Name":               method_ptr_Root_Name,
		"(*Root).Remove":             method_ptr_Root_Remove,
		"(*Root).RemoveAll":          method_ptr_Root_RemoveAll,
		"(*Root).Rename":             method_ptr_Root_Rename,
		"(*Root).Symlink":            method_ptr_Root_Symlink,
		"(*Root).WriteFile":          method_ptr_Root_WriteFile,
		"(*SyscallError).Error":      method_ptr_SyscallError_Error,
		"(*SyscallError).Timeout":    method_ptr_SyscallError_Timeout,
		"(*SyscallError).Unwrap":     method_ptr_SyscallError_Unwrap,
		"Chdir":                      func_Chdir,
		"Chmod":                      func_Chmod,
		"Chown":                      func_Chown,
		"Chtimes":                    func_Chtimes,
		"Clearenv":                   func_Clearenv,
		"CopyFS":                     func_CopyFS,
		"DirFS":                      func_DirFS,
		"Environ":                    func_Environ,
		"Exit":                       func_Exit,
		"Expand":                     func_Expand,
		"ExpandEnv":                  func_ExpandEnv,
		"Getegid":                    func_Getegid,
		"Getenv":                     func_Getenv,
		"Geteuid":                    func_Geteuid,
		"Getgid":                     func_Getgid,
		"Getpagesize":                func_Getpagesize,
		"Getpid":                     func_Getpid,
		"Getppid":                    func_Getppid,
		"Getuid":                     func_Getuid,
		"IsExist":                    func_IsExist,
		"IsNotExist":                 func_IsNotExist,
		"IsPathSeparator":            func_IsPathSeparator,
		"IsPermission":               func_IsPermission,
		"IsTimeout":                  func_IsTimeout,
		"Lchown":                     func_Lchown,
		"Link":                       func_Link,
		"Mkdir":                      func_Mkdir,
		"MkdirAll":                   func_MkdirAll,
		"NewFile":                    func_NewFile,
		"NewSyscallError":            func_NewSyscallError,
		"Remove":                     func_Remove,
		"RemoveAll":                  func_RemoveAll,
		"Rename":                     func_Rename,
		"SameFile":                   func_SameFile,
		"Setenv":                     func_Setenv,
		"Symlink":                    func_Symlink,
		"TempDir":                    func_TempDir,
		"Truncate":                   func_Truncate,
		"Unsetenv":                   func_Unsetenv,
		"WriteFile":                  func_WriteFile,
	})
}

func func_Chdir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Chdir(reg.DirectCallArg[string](ctx, 0)))
}

func func_Chmod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Chmod(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[fs.FileMode](ctx, 1)))
}

func func_Chown(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Chown(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_Chtimes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Chtimes(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1), reg.DirectCallArg[time.Time](ctx, 2)))
}

func func_Clearenv(ctx reg.DirectCallContext) {
	q.Clearenv()
}

func func_CopyFS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CopyFS(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[fs.FS](ctx, 1)))
}

func func_DirFS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DirFS(reg.DirectCallArg[string](ctx, 0)))
}

func func_Environ(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Environ())
}

func func_Exit(ctx reg.DirectCallContext) {
	q.Exit(reg.DirectCallArg[int](ctx, 0))
}

func func_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Expand(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(string) string](ctx, 1)))
}

func func_ExpandEnv(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ExpandEnv(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_File_Chdir(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Chdir(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Chmod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Chmod(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[fs.FileMode](ctx, 1)))
}

func method_ptr_File_Chown(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Chown(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_File_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Close(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Fd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Fd(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Name(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_SetDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).SetDeadline(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_File_SetReadDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).SetReadDeadline(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_File_SetWriteDeadline(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).SetWriteDeadline(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1)))
}

func method_ptr_File_Sync(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Sync(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Truncate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Truncate(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_Getegid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Getegid())
}

func func_Getenv(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Getenv(reg.DirectCallArg[string](ctx, 0)))
}

func func_Geteuid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Geteuid())
}

func func_Getgid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Getgid())
}

func func_Getpagesize(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Getpagesize())
}

func func_Getpid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Getpid())
}

func func_Getppid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Getppid())
}

func func_Getuid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Getuid())
}

func func_IsExist(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsExist(reg.DirectCallArg[error](ctx, 0)))
}

func func_IsNotExist(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsNotExist(reg.DirectCallArg[error](ctx, 0)))
}

func func_IsPathSeparator(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsPathSeparator(reg.DirectCallArg[uint8](ctx, 0)))
}

func func_IsPermission(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsPermission(reg.DirectCallArg[error](ctx, 0)))
}

func func_IsTimeout(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsTimeout(reg.DirectCallArg[error](ctx, 0)))
}

func func_Lchown(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Lchown(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_Link(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Link(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_LinkError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LinkError).Error(reg.DirectCallArg[*q.LinkError](ctx, 0)))
}

func method_ptr_LinkError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LinkError).Unwrap(reg.DirectCallArg[*q.LinkError](ctx, 0)))
}

func func_Mkdir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mkdir(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[fs.FileMode](ctx, 1)))
}

func func_MkdirAll(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MkdirAll(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[fs.FileMode](ctx, 1)))
}

func func_NewFile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFile(reg.DirectCallArg[uintptr](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_NewSyscallError(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSyscallError(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[error](ctx, 1)))
}

func method_ptr_Process_Kill(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Process).Kill(reg.DirectCallArg[*q.Process](ctx, 0)))
}

func method_ptr_Process_Release(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Process).Release(reg.DirectCallArg[*q.Process](ctx, 0)))
}

func method_ptr_Process_Signal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Process).Signal(reg.DirectCallArg[*q.Process](ctx, 0), reg.DirectCallArg[q.Signal](ctx, 1)))
}

func method_ptr_Process_WithHandle(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Process).WithHandle(reg.DirectCallArg[*q.Process](ctx, 0), reg.DirectCallArg[func(handle uintptr)](ctx, 1)))
}

func method_ptr_ProcessState_ExitCode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).ExitCode(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_Exited(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).Exited(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_Pid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).Pid(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).String(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_Success(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).Success(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_Sys(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).Sys(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_SysUsage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).SysUsage(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_SystemTime(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).SystemTime(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func method_ptr_ProcessState_UserTime(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcessState).UserTime(reg.DirectCallArg[*q.ProcessState](ctx, 0)))
}

func func_Remove(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Remove(reg.DirectCallArg[string](ctx, 0)))
}

func func_RemoveAll(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RemoveAll(reg.DirectCallArg[string](ctx, 0)))
}

func func_Rename(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rename(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Root_Chmod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Chmod(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[fs.FileMode](ctx, 2)))
}

func method_ptr_Root_Chown(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Chown(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_ptr_Root_Chtimes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Chtimes(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[time.Time](ctx, 2), reg.DirectCallArg[time.Time](ctx, 3)))
}

func method_ptr_Root_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Close(reg.DirectCallArg[*q.Root](ctx, 0)))
}

func method_ptr_Root_FS(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).FS(reg.DirectCallArg[*q.Root](ctx, 0)))
}

func method_ptr_Root_Lchown(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Lchown(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_ptr_Root_Link(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Link(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Root_Mkdir(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Mkdir(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[fs.FileMode](ctx, 2)))
}

func method_ptr_Root_MkdirAll(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).MkdirAll(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[fs.FileMode](ctx, 2)))
}

func method_ptr_Root_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Name(reg.DirectCallArg[*q.Root](ctx, 0)))
}

func method_ptr_Root_Remove(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Remove(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Root_RemoveAll(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).RemoveAll(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Root_Rename(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Rename(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Root_Symlink(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).Symlink(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Root_WriteFile(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Root).WriteFile(reg.DirectCallArg[*q.Root](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[fs.FileMode](ctx, 3)))
}

func func_SameFile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SameFile(reg.DirectCallArg[fs.FileInfo](ctx, 0), reg.DirectCallArg[fs.FileInfo](ctx, 1)))
}

func func_Setenv(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Setenv(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Symlink(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Symlink(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_SyscallError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyscallError).Error(reg.DirectCallArg[*q.SyscallError](ctx, 0)))
}

func method_ptr_SyscallError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyscallError).Timeout(reg.DirectCallArg[*q.SyscallError](ctx, 0)))
}

func method_ptr_SyscallError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyscallError).Unwrap(reg.DirectCallArg[*q.SyscallError](ctx, 0)))
}

func func_TempDir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TempDir())
}

func func_Truncate(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Truncate(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_Unsetenv(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unsetenv(reg.DirectCallArg[string](ctx, 0)))
}

func func_WriteFile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WriteFile(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[fs.FileMode](ctx, 2)))
}
