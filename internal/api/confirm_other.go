//go:build !windows

package api

import (
	"bufio"
	"fmt"
	"os"
)

func confirmManagement(code string) bool {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	defer tty.Close()
	fmt.Fprintf(tty, "ComputeHub: allow this browser to restart or stop this instance and manage SSH in live mode? If the browser shows %s, type that number: ", code)
	s := bufio.NewScanner(tty)
	return s.Scan() && s.Text() == code
}
