package embed

import (
	"github.com/goplus/ixgo/load/embed"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterEmbedProcessor(embed.Processor{})
}
