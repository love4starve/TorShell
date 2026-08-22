//go:build windows

package main

import (
	"os/exec"
	"strconv"
	"syscall"
)

func startCmd(parts []string) (*exec.Cmd, error) {
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
	return cmd, nil
}

func killCmd(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	}
}
