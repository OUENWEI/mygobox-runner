package main

import (
	"fmt"
	"os"
	"time"

	"github.com/OUENWEI/mygobox-runner"
)

func main() {
	r, err := runner.New(
		runner.WithTimeout(2*time.Second),
		runner.WithMemoryLimitMB(64),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "setup:", err)
		os.Exit(1)
	}

	res, err := r.Run(runner.Request{
		Binary: os.Args[1],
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
