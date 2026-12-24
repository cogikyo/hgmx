package main

import (
	"os"
	"os/exec"
	"syscall"
)

func ownGroup(cmd *exec.Cmd) {}

func killGroup(p *os.Process, sig syscall.Signal) {
	p.Kill()
}
