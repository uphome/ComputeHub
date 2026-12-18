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
	fmt.Fprintf(tty, "ComputeHub: approve browser management? If the browser shows %s, type that number: ", code)
	s := bufio.NewScanner(tty)
	return s.Scan() && s.Text() == code
}
