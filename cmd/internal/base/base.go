/*
 Copyright 2021 The GoPlus Authors (goplus.org)

 Licensed under the Apache License, Version 2.0 (the "License");
 you may not use this file except in compliance with the License.
 You may obtain a copy of the License at

     http://www.apache.org/licenses/LICENSE-2.0

 Unless required by applicable law or agreed to in writing, software
 distributed under the License is distributed on an "AS IS" BASIS,
 WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 See the License for the specific language governing permissions and
 limitations under the License.
*/

// Package base defines shared xtype pieces of the ixgo command,
// in particular logging and the Command structure.
package base

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// A Command is an implementation of an ixgo command
// like ixgo run or ixgo export.
type Command struct {
	// Run runs the command.
	// The args are the arguments after the command name.
	Run func(cmd *Command, args []string)

	// UsageLine is the one-line usage message.
	// The words between "ixgo" and the first flag or argument in the line are taken to be the command name.
	UsageLine string

	// Short is the short description shown in the 'ixgo help' output.
	Short string

	// Long is the detailed command help shown by the command-specific usage.
	Long string

	// Flag is a set of flags specific to this command.
	Flag flag.FlagSet

	// Commands lists the available commands and help topics.
	// The order here is the order in which they are printed by 'ixgo help'.
	// Note that subcommands are in general best avoided.
	Commands []*Command
}

// ixgo command
var Ixgo = &Command{
	UsageLine: "ixgo",
	Short:     `ixgo is a SSA interpreter of Go/XGo source code.`,
	// Commands initialized in package main
}

// LongName returns the command's long name: all the words in the usage line between "xgo" and a flag or argument,
func (c *Command) LongName() string {
	name := c.UsageLine
	name = strings.TrimPrefix(name, "ixgo ")
	if i := strings.IndexAny(name, "[<"); i >= 0 {
		name = name[:i]
	}
	return strings.TrimSpace(name)
}

// Name returns the command's short name: the last word in the usage line before a flag or argument.
func (c *Command) Name() string {
	name := c.LongName()
	if i := strings.LastIndex(name, " "); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// Usage show the command usage.
func (c *Command) Usage(w io.Writer) {
	detail := c.Long
	if detail == "" {
		detail = c.Short
	}
	fmt.Fprintf(w, "%s\n\nUsage: %s\n", detail, c.UsageLine)

	// restore output of flag
	defer c.Flag.SetOutput(c.Flag.Output())

	c.Flag.SetOutput(w)
	c.Flag.PrintDefaults()
	fmt.Fprintln(w)
	os.Exit(2)
}

// Runnable reports whether the command can be run; otherwise
// it is a documentation pseudo-command.
func (c *Command) Runnable() bool {
	return c.Run != nil
}

// Usage is the usage-reporting function, filled in by package main
// but here for reference by other packages.
var Usage func()

// CmdName - "build", "install", "list", "mod tidy", etc.
var CmdName string

// Main runs a command.
func Main(c *Command, app string, args []string) {
	name := c.UsageLine
	if i := strings.Index(name, " ["); i >= 0 {
		c.UsageLine = app + name[i:]
	}
	c.Run(c, args)
}
