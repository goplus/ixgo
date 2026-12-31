//go:build linknamefix
// +build linknamefix

package exec

import (
	"io"
	"net/http"
	"time"
	_ "unsafe"

	"github.com/goplus/ixgo"
)

//go:linkname serveContent net/http.serveContent
func serveContent(w http.ResponseWriter, r *http.Request, name string, modtime time.Time, sizeFunc func() (int64, error), content io.ReadSeeker)

//go:linkname toHTTPError net/http.toHTTPError
func toHTTPError(err error) (msg string, httpStatus int)

func init() {
	ixgo.RegisterExternal("net/http.serveContent", serveContent)
	ixgo.RegisterExternal("net/http.toHTTPError", toHTTPError)
}
