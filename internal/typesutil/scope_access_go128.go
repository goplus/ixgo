//go:build go1.28
// +build go1.28

package typesutil

import "go/types"

func (s *Scope) elements() map[string]types.Object { return s.objects }
