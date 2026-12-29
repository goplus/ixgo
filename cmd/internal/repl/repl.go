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

package repl

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/cmd/internal/base"
	"github.com/goplus/ixgo/cmd/internal/flags"
	ixgoversion "github.com/goplus/ixgo/cmd/internal/version"
	"github.com/goplus/ixgo/internal/buildtag"
	"github.com/goplus/ixgo/repl"
	"github.com/peterh/liner"
)

// Cmd - ixgo test
var Cmd = &base.Command{
	UsageLine: "ixgo repl [flags]",
	Short:     "ixgo repl mode",
}

var (
	flag          = &Cmd.Flag
	flagGoPlus    bool
	flagGoOnly    bool
	flagDumpInstr bool
	flagTrace     bool
	flagExpGC     bool
)

func init() {
	Cmd.Run = runCmd
	flags.AddBackendFlag(flag)
	flag.BoolVar(&flagGoPlus, "xgo", true, "support XGo mode")
	flag.BoolVar(&flagGoOnly, "go", false, "use Go mode only")
	flag.BoolVar(&flagDumpInstr, "dump", false, "dump SSA instruction code")
	flag.BoolVar(&flagTrace, "trace", false, "trace interpreter code")
	flag.BoolVar(&flagExpGC, "exp-gc", true, "experimental support runtime.GC")
}

// LinerUI implements repl.UI interface.
type LinerUI struct {
	state  *liner.State
	prompt string
}

// SetPrompt is required by repl.UI interface.
func (u *LinerUI) SetPrompt(prompt string) {
	u.prompt = prompt
}

// Printf is required by repl.UI interface.
func (u *LinerUI) Printf(format string, a ...interface{}) {
	fmt.Printf(format, a...)
}

var ()

var helpGo string = `Use ?expr to dump expr information
Use ?pkg.symbol to dump pkg symbol information
Use help() to show help information
Use exit() or Ctrl-D to exit`

var helpGop string = `Use ?expr to dump expr information
Use ?pkg.symbol to dump pkg symbol information
Use help to show help information
Use exit or Ctrl-D to exit`

var (
	gopVersion    string
	supportGoplus bool
)

func welcomeGo() string {
	var ext string
	if buildtag.LLGo {
		ext = "llgo "
	}
	return fmt.Sprintf("iXGo %v (build %v%v %v/%v)", ixgoversion.ProductVersion(), ext, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func runCmd(cmd *base.Command, args []string) {
	err := flag.Parse(args)
	if err != nil {
		os.Exit(2)
	}
	if flagGoOnly {
		flagGoPlus = false
	}
	var help string
	welcome := welcomeGo()
	if supportGoplus && flagGoPlus {
		welcome += " (XGo version " + gopVersion + ")"
		help = helpGop
	} else {
		help = helpGo
	}
	fmt.Println(welcome)
	fmt.Println(help)

	state := liner.NewLiner()
	defer state.Close()

	// state.SetCtrlCAborts(true)
	state.SetMultiLineMode(true)
	state.SetCompleter(func(line string) []string {
		if strings.TrimSpace(line) == "" {
			return []string{line + "    "}
		}
		return nil
	})
	ui := &LinerUI{state: state}
	var mode ixgo.Mode
	if flagDumpInstr {
		mode |= ixgo.EnableDumpInstr
	}
	if flagTrace {
		mode |= ixgo.EnableTracing
	}
	if flagExpGC {
		mode |= ixgo.ExperimentalSupportGC
	}
	var r *repl.REPL
	ixgo.RegisterCustomBuiltin("exit", func() {
		i := r.Interp()
		if i == nil {
			// The first revision has no published interpreter yet.
			i = new(ixgo.Interp)
		}
		i.Exit(0)
	})
	ixgo.RegisterCustomBuiltin("help", func() {
		fmt.Println(help)
	})
	ctx := ixgo.NewContext(mode)
	ctx.Backend = flags.Backend
	r = repl.NewREPLContext(ctx)
	r.SetUI(ui)
	if supportGoplus && flagGoPlus {
		r.SetFileName("main.xgo")
	}
	for {
		line, err := ui.state.Prompt(ui.prompt)
		if err != nil {
			if err == liner.ErrPromptAborted || err == io.EOF {
				fmt.Printf("exit\n")
				break
			}
			fmt.Printf("Problem reading line: %v\n", err)
			continue
		}
		if strings.TrimSpace(line) == "?" {
			fmt.Println(help)
			continue
		}
		if line != "" {
			state.AppendHistory(line)
		}
		err = r.Run(line)
		switch e := err.(type) {
		case nil:
			//
		case ixgo.ExitError:
			fmt.Printf("exit %v\n", int(e))
			return
		default:
			fmt.Printf("error: %v\n", err)
		}
	}
}
