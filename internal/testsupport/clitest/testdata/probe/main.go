// Command probe is a small command for clitest's own tests. It prints its working directory
// and environment, appends its arguments to GITHUB_OUTPUT and GITHUB_STEP_SUMMARY, runs
// "gcloud probe" from PATH, and exits with the code given by EXIT_CODE.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	wd, _ := os.Getwd()
	fmt.Println("dir=" + wd)
	for _, kv := range os.Environ() {
		fmt.Println("env=" + kv)
	}
	fmt.Fprintln(os.Stderr, "args="+strings.Join(os.Args[1:], " "))
	for _, name := range []string{"GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"} {
		if path := os.Getenv(name); path != "" {
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
			if err == nil {
				fmt.Fprintf(f, "%s:%s\n", name, strings.Join(os.Args[1:], " "))
				f.Close()
			}
		}
	}
	cmd := exec.Command("gcloud", "probe")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
	code, _ := strconv.Atoi(os.Getenv("EXIT_CODE"))
	os.Exit(code)
}
