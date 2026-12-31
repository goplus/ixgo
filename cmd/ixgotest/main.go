package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/build"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var (
	gorootTestSkips = make(map[string]string)
)

func init() {
	if runtime.GOARCH == "386" {
		gorootTestSkips["printbig.go"] = "load failed"
		gorootTestSkips["peano.go"] = "stack overflow"
	}
	gorootTestSkips["closure.go"] = "runtime.ReadMemStats"
	gorootTestSkips["divmod.go"] = "slow, 16.771s"
	gorootTestSkips["nilptr.go"] = "skip drawin"
	gorootTestSkips["heapsampling.go"] = "runtime.MemProfileRecord"
	// gorootTestSkips["stackobj.go"] = "skip gc"
	// gorootTestSkips["stackobj3.go"] = "skip gc"
	gorootTestSkips["nilptr_aix.go"] = "skip"
	// gorootTestSkips["init1.go"] = "skip gc"
	gorootTestSkips["fixedbugs/issue24491b.go"] = "timeout"
	gorootTestSkips["fixedbugs/issue11656.go"] = "ignore"
	// gorootTestSkips["fixedbugs/issue15281.go"] = "runtime.ReadMemStats"
	// gorootTestSkips["fixedbugs/issue27518b.go"] = "BUG, runtime.SetFinalizer"
	// gorootTestSkips["fixedbugs/issue32477.go"] = "BUG, runtime.SetFinalizer"
	gorootTestSkips["fixedbugs/issue4618.go"] = "testing.AllocsPerRun"
	gorootTestSkips["fixedbugs/issue4667.go"] = "testing.AllocsPerRun"
	gorootTestSkips["fixedbugs/issue8606b.go"] = "BUG, optimization check"
	gorootTestSkips["chan/select5.go"] = "bug, select case expr call order"

	// fixedbugs/issue7740.go
	// const ulp = (1.0 + (2.0 / 3.0)) - (5.0 / 3.0)
	// Go 1.14 1.15 1.16 ulp = 1.4916681462400413e-154
	// Go 1.17 1.18 ulp = 0

	// go1.24.3 => 24
	ver, err := strconv.Atoi(runtime.Version()[4:6])
	if err != nil {
		panic("version error")
	}
	if ver < 27 {
		gorootTestSkips["fixedbugs/issue18149.go"] = "runtime.Caller macos //line not support c:/foo/bar.go:987"
		gorootTestSkips["fixedbugs/issue22662.go"] = "runtime.Caller got $goroot/test/fixedbugs/foo.go:1; want foo.go:1"
	}
	switch {
	case ver >= 17:
		// gorootTestSkips["fixedbugs/issue45045.go"] = "runtime.SetFinalizer"
		// gorootTestSkips["fixedbugs/issue46725.go"] = "runtime.SetFinalizer"
		// gorootTestSkips["abi/fibish.go"] = "slow, 3.997s" // memo 0.050s
		// gorootTestSkips["abi/fibish_closure.go"] = "slow, 6.371s" // memo 0.049s
		// gorootTestSkips["abi/uglyfib.go"] = "slow, 114.526s" // memo 0.048s
		// gorootTestSkips["fixedbugs/issue23017.go"] = "BUG" //fixed https://github.com/golang/go/issues/55086

		// gorootTestSkips["typeparam/issue376214.go"] = "build SSA package error: variadic parameter must be of unnamed slice type"
		//go1.20
		gorootTestSkips["fixedbugs/bug514.go"] = "skip cgo"
		gorootTestSkips["fixedbugs/issue40954.go"] = "skip cgo"
		gorootTestSkips["fixedbugs/issue42032.go"] = "skip cgo"
		gorootTestSkips["fixedbugs/issue42076.go"] = "skip cgo"
		gorootTestSkips["fixedbugs/issue46903.go"] = "skip cgo"
		gorootTestSkips["fixedbugs/issue51733.go"] = "skip cgo"
		//go1.21
		gorootTestSkips["fixedbugs/issue19658.go"] = "skip command"
		// gorootTestSkips["fixedbugs/issue57823.go"] = "GC"
		if ver == 18 {
			gorootTestSkips["typeparam/cons.go"] = "skip golang.org/x/tools v0.7.0 on go1.18"
			gorootTestSkips["typeparam/list2.go"] = "skip golang.org/x/tools v0.7.0 on go1.18"
		}
		if ver >= 22 {
			gorootTestSkips["fixedbugs/bug369.go"] = "skip command"
			gorootTestSkips["fixedbugs/issue10607.go"] = "skip command"
			gorootTestSkips["fixedbugs/issue21317.go"] = "skip command"
			gorootTestSkips["fixedbugs/issue38093.go"] = "skip js"
			gorootTestSkips["fixedbugs/issue9355.go"] = "skip command"
			gorootTestSkips["fixedbugs/issue69110.go"] = "skip runtime link"
			gorootTestSkips["linkmain_run.go"] = "skip link"
			gorootTestSkips["linkobj.go"] = "skip link"
			gorootTestSkips["linkx_run.go"] = "skip link"
		}
		// if ver >= 26 {
		// 	gorootTestSkips["rangegen.go"] = "support by x/tools v0.50: goto to range-over-func label restarts the iterator"
		// }
		if ver >= 27 {
			gorootTestSkips["genmeth1.go"] = "buld ssa package error: assertion failed"
		}
		if ver >= 28 {
			gorootTestSkips["abi/method_wrapper_notinheap.go"] = "requires compiler-generated not-in-heap method wrappers"
			gorootTestSkips["fixedbugs/issue83465.go"] = "requires native goroutine stack addresses and allocator span placement"
			gorootTestSkips["fixedbugs/issue83504.go"] = "tests gc-specific escape analysis for multi-assignment"
			gorootTestSkips["fixedbugs/notinheap-splitstore.go"] = "requires compiler and GC not-in-heap pointer metadata"
		}
		if ver >= 28 && os.Getenv("GOEXPERIMENT") != "simd" {
			gorootTestSkips["fixedbugs/issue81571.go"] = "requires GOEXPERIMENT=simd"
			gorootTestSkips["fixedbugs/issue83803.go"] = "requires GOEXPERIMENT=simd"
		}
	case ver == 16:
		gorootTestSkips["fixedbugs/issue7740.go"] = "BUG, const float"
	case ver == 15:
		gorootTestSkips["fixedbugs/issue15039.go"] = "BUG, uint64 -> string"
		gorootTestSkips["fixedbugs/issue9355.go"] = "TODO, chdir"
		gorootTestSkips["fixedbugs/issue7740.go"] = "BUG, const float"
	case ver == 14:
		gorootTestSkips["fixedbugs/issue9355.go"] = "TODO, chdir"
		gorootTestSkips["fixedbugs/issue7740.go"] = "BUG, const float"
	}

	if runtime.GOOS == "windows" {
		gorootTestSkips["env.go"] = "skip GOARCH"
		gorootTestSkips["fixedbugs/issue15002.go"] = "skip windows"
		gorootTestSkips["fixedbugs/issue5493.go"] = "skip windows"
		gorootTestSkips["fixedbugs/issue5963.go"] = "skip windows"
		gorootTestSkips["fixedbugs/issue79874.go"] = "skip windows"
		if ver >= 22 {
			gorootTestSkips["recover4.go"] = "skip windows"
			gorootTestSkips["sigchld.go"] = "skip windows"
		}

		skips := make(map[string]string)
		for k, v := range gorootTestSkips {
			skips[filepath.FromSlash(k)] = v
		}
		gorootTestSkips = skips
	} else if runtime.GOOS == "darwin" {
		gorootTestSkips["locklinear.go"] = "skip github"
		gorootTestSkips["env.go"] = "skip github"
	}
}

var (
	cmdGo   string
	cmdIxgo string
)

func findCommands() {
	var err error
	cmdIxgo, err = exec.LookPath("ixgo")
	if err != nil {
		panic(fmt.Sprintf("not found ixgo: %v", err))
	}
	cmdGo, err = exec.LookPath("go")
	if err != nil {
		panic(fmt.Sprintf("not found go: %v", err))
	}
}

func runCommand(backend, input string, chkout bool) bool {
	fmt.Println("Input:", input)
	start := time.Now()
	args := []string{"run", "-exp-gc"}
	if backend != "" {
		args = append(args, "-backend="+backend)
	}
	cmd := exec.Command(cmdIxgo, append(args, input)...)
	data, err := cmd.CombinedOutput()
	if len(data) > 0 {
		fmt.Println(string(data))
	}
	if chkout {
		if chk, e := ioutil.ReadFile(input[:len(input)-3] + ".out"); e == nil {
			if bytes.Compare(data, chk) != 0 {
				err = fmt.Errorf("-- output check error --\n%v", string(chk))
			}
		}
	}

	sec := time.Since(start).Seconds()
	if err != nil || bytes.Contains(data, []byte("BUG")) {
		fmt.Println(err)
		fmt.Printf("FAIL %0.3fs\n", sec)
		return false
	}
	fmt.Printf("PASS %0.3fs\n", sec)
	return true
}

func printFailures(failures []string) {
	if failures != nil {
		fmt.Println("The following tests failed:")
		for _, f := range failures {
			fmt.Printf("\t%s\n", f)
		}
	}
}

type runfile struct {
	filePath string // go source file path
	checkOut bool   // check output file.out
}

// $GOROOT/test/*.go runs
func getGorootTestRuns() (dir string, run []runfile, runoutput []string) {
	dir = filepath.Join(build.Default.GOROOT, "test")
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if path == dir {
				return nil
			}
			_, n := filepath.Split(path)
			switch n {
			case "bench", "dwarf", "codegen":
				return filepath.SkipDir
			// typeparam tests now run on all supported versions
			default:
				if strings.Contains(n, ".dir") {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		data, err := ioutil.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Split(string(data), "\n")
		if len(lines) > 0 {
			line := strings.TrimSpace(lines[0])
			if line != "// run" && line != "// run -gcflags=-G=3" && line != "// runoutput" {
				return nil
			}
			match, err := build.Default.MatchFile(filepath.Dir(path), info.Name())
			if err != nil {
				return err
			}
			if !match {
				fmt.Println("Skip:", path, "build constraints")
				return nil
			}
			if line != "// runoutput" {
				rf := runfile{filePath: path}
				if s, err := os.Stat(path[:len(path)-3] + ".out"); err == nil && !s.IsDir() {
					rf.checkOut = true
				}
				run = append(run, rf)
			} else {
				runoutput = append(runoutput, path)
			}
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	return
}

func execRunoutput(input string) (string, error) {
	cmd := exec.Command(cmdGo, "run", input)
	cmd.Dir = filepath.Dir(filepath.Dir(input))
	data, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, data)
	}
	fileName := filepath.Join(os.TempDir(), "tmp.go")
	err = ioutil.WriteFile(fileName, data, 0666)
	if err != nil {
		return "", err
	}
	return fileName, nil
}

func main() {
	backend := flag.String("backend", "", "interpreter backend: stack or bytecode (default: ixgo CLI default)")
	flag.Parse()
	if flag.NArg() != 0 || (*backend != "" && *backend != "stack" && *backend != "bytecode") {
		flag.Usage()
		os.Exit(2)
	}
	findCommands()
	dir, runs, runoutput := getGorootTestRuns()
	var failures []string
	start := time.Now()
	for _, input := range runs {
		f := input.filePath[len(dir)+1:]
		if info, ok := gorootTestSkips[f]; ok {
			fmt.Println("Skip:", input.filePath, info)
			continue
		}
		if !runCommand(*backend, input.filePath, input.checkOut) {
			failures = append(failures, input.filePath)
		}
	}
	for _, input := range runoutput {
		f := input[len(dir)+1:]
		if info, ok := gorootTestSkips[f]; ok {
			fmt.Println("Skip:", input, info)
			continue
		}
		fmt.Println("runoutput:", input)
		file, err := execRunoutput(input)
		if err != nil {
			fmt.Printf("go run %v error, %v\n", input, err)
			failures = append(failures, input)
			continue
		}
		if !runCommand(*backend, file, false) {
			failures = append(failures, input)
		}
	}
	printFailures(failures)
	fmt.Printf("time: %.3fs\n", time.Since(start).Seconds())
	if failures != nil {
		os.Exit(2)
	}
}
