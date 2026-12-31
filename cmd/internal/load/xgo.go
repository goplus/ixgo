//go:build !go1.28
// +build !go1.28

/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package load

import (
	"io/ioutil"
	"path/filepath"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/xgobuild"
	_ "github.com/goplus/ixgo/xgobuild/pkg"
	"github.com/goplus/xgo/env"
)

const SupportXGo = true

func XGoVersion() string { return env.Version() }

func prepareXGo(ctx *ixgo.Context, path string, isDir bool) error {
	if !isDir {
		return nil
	}
	data, err := xgobuild.BuildDir(ctx, path)
	if err != nil {
		return err
	}
	return ioutil.WriteFile(filepath.Join(path, "xgo_autogen.go"), data, 0666)
}
