//go:build windows

package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const SupervisorName = "TianYanStudentGuard"

const studentTaskName = "TianYanStudent"

// InstallSupervisor installs a LocalSystem watchdog. The interactive student
// client remains in the logged-in desktop session; this service only restarts
// its scheduled task if both user-session watchdog processes are gone.
func InstallSupervisor(exePath string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	if s, err := m.OpenService(SupervisorName); err == nil {
		defer s.Close()
		if err := s.Start("-supervisor"); err != nil && err != windows.ERROR_SERVICE_ALREADY_RUNNING {
			return fmt.Errorf("start existing service %s: %w", SupervisorName, err)
		}
		return nil
	}
	s, err := m.CreateService(SupervisorName, exePath, mgr.Config{
		DisplayName: "TianYan Student Watchdog",
		Description: "Keeps the managed TianYan student client available in the active desktop session",
		StartType:   mgr.StartAutomatic,
	}, "-supervisor")
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 3 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 3 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 3 * time.Second},
	}, 0); err != nil {
		_ = s.Delete()
		return err
	}
	if err := s.Start("-supervisor"); err != nil {
		_ = s.Delete()
		return fmt.Errorf("start watchdog service: %w", err)
	}
	return nil
}

func UninstallSupervisor() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(SupervisorName)
	if err == windows.ERROR_SERVICE_DOES_NOT_EXIST {
		return nil
	}
	if err != nil {
		return err
	}
	defer s.Close()
	status, err := s.Query()
	if err != nil {
		return err
	}
	if status.State != svc.Stopped {
		if _, err := s.Control(svc.Stop); err != nil && err != windows.ERROR_SERVICE_NOT_ACTIVE {
			return err
		}
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			status, err = s.Query()
			if err != nil {
				return err
			}
			if status.State == svc.Stopped {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if status.State != svc.Stopped {
			return fmt.Errorf("service %s did not stop in time", SupervisorName)
		}
	}
	return s.Delete()
}

func RunSupervisor() error { return svc.Run(SupervisorName, &supervisorService{}) }

type supervisorService struct{}

func (s *supervisorService) Execute(_ []string, requests <-chan svc.ChangeRequest, statuses chan<- svc.Status) (bool, uint32) {
	statuses <- svc.Status{State: svc.StartPending}
	statuses <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case request := <-requests:
			if request.Cmd == svc.Stop || request.Cmd == svc.Shutdown {
				statuses <- svc.Status{State: svc.StopPending}
				return false, 0
			}
		case <-ticker.C:
			ensureStudentSession()
		}
	}
}

func ensureStudentSession() {
	sessionID := windows.WTSGetActiveConsoleSessionId()
	if sessionID == 0xffffffff || installedStudentRunning(sessionID) {
		return
	}
	_ = execTaskRun()
}

func installedStudentRunning(sessionID uint32) bool {
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	cleanExe := strings.ToLower(filepath.Clean(exePath))
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	if err := windows.Process32First(snapshot, &entry); err != nil {
		return false
	}
	for {
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), filepath.Base(exePath)) {
			var processSession uint32
			if windows.ProcessIdToSessionId(entry.ProcessID, &processSession) == nil && processSession == sessionID {
				process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, entry.ProcessID)
				if err == nil {
					pathBuffer := make([]uint16, 32768)
					pathSize := uint32(len(pathBuffer))
					if windows.QueryFullProcessImageName(process, 0, &pathBuffer[0], &pathSize) == nil && strings.EqualFold(filepath.Clean(windows.UTF16ToString(pathBuffer[:pathSize])), cleanExe) {
						windows.CloseHandle(process)
						return true
					}
					windows.CloseHandle(process)
				}
			}
		}
		if err := windows.Process32Next(snapshot, &entry); err != nil {
			return false
		}
	}
}

func execTaskRun() error {
	return exec.Command("schtasks", "/Run", "/TN", studentTaskName).Run()
}
