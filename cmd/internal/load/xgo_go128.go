//go:build go1.28
// +build go1.28

package load

import (
	"errors"

	"github.com/goplus/ixgo"
)

const SupportXGo = false

func XGoVersion() string { return "" }

func prepareXGo(*ixgo.Context, string, bool) error {
	return errors.New("XGo source is not supported by this build of ixgo")
}
