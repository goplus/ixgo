//go:build !ixgo_legacy_stack && !llgo && !goplus.ifacefuncval

package ixgo_test

// Match the CLI's slot capacity when testing several interpreted packages in
// one process, including successive REPL revisions.
import _ "github.com/goplus/reflectx/icall/icall8192"
