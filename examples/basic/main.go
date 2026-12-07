package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/OUENWEI/mygobox-runner"
)

func main() {
	stdin := flag.String("stdin", "", "optional text sent to the workload")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: basic [-stdin text] /path/to/static-binary")
		os.Exit(2)
	}
	r, err := runner.New(
		runner.WithTimeout(2*time.Second),
		runner.WithMemoryLimitMB(64),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "setup:", err)
		os.Exit(1)
	}

	res, err := r.Run(runner.Request{
		Binary: flag.Arg(0),
		Stdin:  strings.NewReader(*stdin),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "run:", err)
		os.Exit(1)
	}
	fmt.Printf("verdict=%s wall=%s cpu=%s memory=%dKB\n", res.Verdict, res.WallTime, res.CPUTime, res.MemoryKB)
	os.Stdout.Write(res.Stdout)
	os.Stderr.Write(res.Stderr)
	if !res.OK() {
		os.Exit(1)
	}
}
