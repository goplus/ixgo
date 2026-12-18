// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.21 && !go1.22
// +build go1.21,!go1.22

package buffer

import (
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "buffer",
		Path: "log/slog/internal/buffer",
		Deps: map[string]string{
			"sync": "sync",
		},
		Source: source,
	})
}

var source = "package buffer\n\nimport \"sync\"\n\ntype Buffer []byte\n\nvar bufPool = sync.Pool{\n\tNew: func() any {\n\t\tb := make([]byte, 0, 1024)\n\t\treturn (*Buffer)(&b)\n\t},\n}\n\nfunc New() *Buffer {\n\treturn bufPool.Get().(*Buffer)\n}\n\nfunc (b *Buffer) Free() {\n\n\tconst maxBufferSize = 16 << 10\n\tif cap(*b) <= maxBufferSize {\n\t\t*b = (*b)[:0]\n\t\tbufPool.Put(b)\n\t}\n}\n\nfunc (b *Buffer) Reset() {\n\t*b = (*b)[:0]\n}\n\nfunc (b *Buffer) Write(p []byte) (int, error) {\n\t*b = append(*b, p...)\n\treturn len(p), nil\n}\n\nfunc (b *Buffer) WriteString(s string) (int, error) {\n\t*b = append(*b, s...)\n\treturn len(s), nil\n}\n\nfunc (b *Buffer) WriteByte(c byte) error {\n\t*b = append(*b, c)\n\treturn nil\n}\n\nfunc (b *Buffer) WritePosInt(i int) {\n\tb.WritePosIntWidth(i, 0)\n}\n\nfunc (b *Buffer) WritePosIntWidth(i, width int) {\n\n\tif i < 0 {\n\t\tpanic(\"negative int\")\n\t}\n\n\tvar bb [20]byte\n\tbp := len(bb) - 1\n\tfor i >= 10 || width > 1 {\n\t\twidth--\n\t\tq := i / 10\n\t\tbb[bp] = byte('0' + i - q*10)\n\t\tbp--\n\t\ti = q\n\t}\n\n\tbb[bp] = byte('0' + i)\n\tb.Write(bb[bp:])\n}\n\nfunc (b *Buffer) String() string {\n\treturn string(*b)\n}\n"
