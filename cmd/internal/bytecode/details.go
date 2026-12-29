package bytecode

import (
	"bufio"
	"fmt"
	"go/types"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"

	bc "github.com/goplus/ixgo/internal/bytecode"
)

func printInfo(out io.Writer, p *bc.Program, decoder ...*bc.TypeDecoder) error {
	var dec *bc.TypeDecoder
	var err error
	if len(decoder) != 0 {
		dec = decoder[0]
		if dec == nil {
			return fmt.Errorf("bytecode: nil type decoder")
		}
	} else {
		dec, err = bc.ValidateTypes(p)
	}
	if err != nil {
		return err
	}
	typeName := func(id bc.TypeID) string {
		if id == 0 {
			return "-"
		}
		t, _ := dec.Type(id) // Type IDs have been validated.
		return quoteControl(types.TypeString(t, (*types.Package).Path))
	}
	typeRef := func(id bc.TypeID) string {
		if id == 0 {
			return "-"
		}
		return fmt.Sprintf("#%d %s", id, typeName(id))
	}

	w := bufio.NewWriter(out)
	recoverStatus := "enabled"
	if p.Mode&bc.ModeDisableRecover != 0 {
		recoverStatus = "disabled"
	}
	gcStatus := "disabled"
	if p.GC {
		gcStatus = "enabled"
	}
	fmt.Fprintf(w, "Bytecode version: %d\nMain package: %q\nTarget: %q/%q\nToolchain: %q (%q)\nEmbedded SSA trace: %s\nRecover: %s\nGC: %s\n",
		p.Version, p.Main, p.GOOS, p.GOARCH, p.GoVersion, p.Compiler, traceSummary(p), recoverStatus, gcStatus)
	fmt.Fprintf(w, "\nPackages: %d\n", len(p.Packages))
	for _, pkg := range p.Packages {
		var suffix string
		if !pkg.Host && pkg.Path != "unsafe" {
			suffix = " <bytecode>"
		}
		fmt.Fprintf(w, "  %q%s\n", pkg.Path, suffix)
	}
	var imports []string
	for path := range hostSymbolPackages(p) {
		if path != "unsafe" {
			imports = append(imports, "github.com/goplus/ixgo/pkg/"+path)
		}
	}
	slices.Sort(imports)
	fmt.Fprintf(w, "\nImports: %d\n", len(imports))
	for _, path := range imports {
		fmt.Fprintf(w, "  %q\n", path)
	}
	fmt.Fprintf(w, "\nTypes: %d\n", len(p.Types.Types))
	for i, t := range p.Types.Types {
		id := bc.TypeID(i + 1)
		fmt.Fprintf(w, "  %s", typeRef(id))
		if t.Underlying != 0 {
			fmt.Fprintf(w, " underlying=#%d", t.Underlying)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "\nFunctions: %d\n", len(p.Functions))
	for i, f := range p.Functions {
		fmt.Fprintf(w, "  #%d %q: %s\n", i+1, f.Name, typeRef(f.Signature))
	}
	fmt.Fprintf(w, "\nGlobals: %d\n", len(p.Globals))
	for _, g := range p.Globals {
		fmt.Fprintf(w, "  %q: %s", g.Name, typeRef(g.Type))
		switch {
		case g.Alias != "":
			fmt.Fprintf(w, " [alias -> %q]", g.Alias)
		case g.Binding != "":
			fmt.Fprintf(w, " [linkname -> %q]", g.Binding)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "\nExternals: %d\n", len(p.Externals))
	for _, e := range p.Externals {
		fmt.Fprintf(w, "  %q: %s", e.Symbol, typeRef(e.Signature))
		if e.Link {
			fmt.Fprintf(w, " [linkname package=%q name=%q]", e.Package, e.Name)
		}
		if e.Receiver != 0 {
			fmt.Fprintf(w, " receiver=%s", typeRef(e.Receiver))
		}
		fmt.Fprintln(w)
	}
	return w.Flush()
}

func traceSummary(p *bc.Program) string {
	count := 0
	for _, f := range p.Functions {
		if len(f.Trace) != 0 {
			count++
		}
	}
	if count == 0 {
		return "no"
	}
	return fmt.Sprintf("yes (%d/%d functions)", count, len(p.Functions))
}

func quoteControl(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) {
			b.WriteString(strconv.QuoteRune(r)[1 : len(strconv.QuoteRune(r))-1])
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// hostSymbolPackages reports packages named by external function and global bindings.
func hostSymbolPackages(p *bc.Program) map[string]bool {
	host := make(map[string]bool, len(p.Packages))
	for _, pkg := range p.Packages {
		host[pkg.Path] = pkg.Host
	}
	packages := make(map[string]bool)
	for _, e := range p.Externals {
		if e.Package != "" && !e.Link {
			// A host method can refer to a package outside Program.Packages.
			if isHost, recorded := host[e.Package]; isHost || !recorded {
				packages[e.Package] = true
			}
		}
	}
	for _, g := range p.Globals {
		if !g.Host {
			continue
		}
		if i := strings.LastIndexByte(g.Name, '.'); i > 0 && host[g.Name[:i]] {
			packages[g.Name[:i]] = true
		}
	}
	return packages
}
