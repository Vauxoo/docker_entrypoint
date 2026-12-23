package utils

import (
	"log/slog"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"syscall"

	"github.com/google/shlex"
)

// GetUserUIDs returns the user UID and default GID
func GetUserUIDs(username string) (uint32, uint32, error) {
	u, err := user.Lookup(username)

	if err != nil {
		return 0, 0, err
	}

	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return 0, 0, err
	}

	gid, err := strconv.Atoi(u.Gid)
	if err != nil {
		return 0, 0, err
	}
	return uint32(uid), uint32(gid), nil
}

// RunAndLogCmdAs is just a wrapper for exec, run the command and print the stdout and stderr,
// also can be executed as another user if user != ""
func RunAndLogCmdAs(cmd string, userName string, env []string) error {
	var err error
	if userName == "" {
		userN, err := user.Current()
		if err != nil {
			return err
		}
		userName = userN.Name
	}
	uid, gid, err := GetUserUIDs(userName)
	if err != nil {
		return err
	}

	parts, err := shlex.Split(cmd)
	if err != nil {
		return err
	}
	cmdS := exec.Command(parts[0], parts[1:]...)
	cmdS.SysProcAttr = &syscall.SysProcAttr{}
	cmdS.SysProcAttr.Credential = &syscall.Credential{
		Uid: uid,
		Gid: gid,
	}

	cmdS.Env = os.Environ()
	if env != nil {
		cmdS.Env = append(cmdS.Env, env...)
	}

	cmdS.Stdout = os.Stdout
	cmdS.Stderr = os.Stdout
	slog.Debug("Starting command", "command", cmd)
	err = cmdS.Start()
	if err != nil {
		slog.Error("Error starting the command", "error", err)
		return err
	}

	err = cmdS.Wait()
	if err != nil {
		slog.Error("Error running the command", "error", err)
		return err
	}
	return nil

}

// Copy copies a single file from src to dst
func Copy(src, dst string) error {
	srcF, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcF.Close()
	dstF, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstF.Close()
	_, err = dstF.ReadFrom(srcF)
	return err
}
