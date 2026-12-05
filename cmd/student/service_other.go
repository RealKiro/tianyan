//go:build !windows

package main

import (
	"errors"

	"tianyan/internal/student"
)

func serviceInstall() error       { return errors.New("服务模式仅支持 Windows") }
func serviceUninstall() error     { return errors.New("服务模式仅支持 Windows") }
func supervisorInstall() error    { return errors.New("学生端系统守护服务仅支持 Windows") }
func supervisorUninstall() error  { return nil }
func runSupervisorService() error { return errors.New("学生端系统守护服务仅支持 Windows") }
func runService(cfg student.Config) error {
	return errors.New("服务模式仅支持 Windows")
}
