package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/OUENWEI/mygobox-runner"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: features /path/to/static-binary")
		os.Exit(2)
	}
	r, err := runner.New(runner.WithWorkDirLimitKB(256))
	if err != nil {
		fmt.Fprintln(os.Stderr, "setup:", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := r.RunContext(ctx, runner.Request{
		Binary:     os.Args[1],
		Args:       []string{"alpha", "beta"},
		Stdin:      strings.NewReader("from-stdin"),
		WorkDir:    true,
		InputFiles: map[string][]byte{"seed.txt": []byte("seed-data")},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "run:", err)
		os.Exit(1)
	}
	fmt.Printf("verdict=%s wall=%s\n", res.Verdict, res.WallTime)
	fmt.Print(string(res.Stdout))
	for name, data := range res.WorkDirFiles {
		fmt.Printf("file %s=%q\n", name, string(data))
	}
}
