package sudo

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"
)

const (
	cachedTimeout = 3 * time.Second
	verifyTimeout = 30 * time.Second

	MAX_REMOTE_FAILURES = 3
	REMOTE_LOCK         = 15 * time.Minute
)

var (
	remoteMu          sync.Mutex
	remoteFailures    int
	remoteLockedUntil time.Time
)

func Cached(ctx context.Context) bool {
	if os.Geteuid() == 0 {
		return true
	}
	probeCtx, cancel := context.WithTimeout(ctx, cachedTimeout)
	defer cancel()
	return exec.CommandContext(probeCtx, "sudo", "-n", "-v").Run() == nil
}

func Verify(ctx context.Context, password string) error {
	if os.Geteuid() == 0 {
		return nil
	}
	if Cached(ctx) {
		return nil
	}
	return authenticate(ctx, password)
}

func VerifyRemote(ctx context.Context, password string) error {
	if password == "" {
		return msg.New(msg.Invalid, "password", "is required")
	}
	if strings.ContainsAny(password, "\r\n") {
		return msg.New(msg.Invalid, "password", "must be a single line")
	}

	remoteMu.Lock()
	defer remoteMu.Unlock()

	if wait := time.Until(remoteLockedUntil); wait > 0 {
		return msg.New(msg.Limit, "password", "too many failed attempts; retry in %s or approve on the machine running Agenvoy", wait.Round(time.Second))
	}
	if err := requirePassword(ctx); err != nil {
		return err
	}
	if err := authenticate(ctx, password, "-k"); err != nil {
		remoteFailures++
		if remoteFailures >= MAX_REMOTE_FAILURES {
			remoteFailures = 0
			remoteLockedUntil = time.Now().Add(REMOTE_LOCK)
		}
		return err
	}
	remoteFailures = 0
	return authenticate(ctx, password)
}

func requirePassword(ctx context.Context) error {
	denied := msg.New(msg.Denied, "sudo", "asks no password for this user, so a remote approval cannot be verified; approve on the machine running Agenvoy")
	if os.Geteuid() == 0 {
		return denied
	}
	probeCtx, cancel := context.WithTimeout(ctx, cachedTimeout)
	defer cancel()
	err := exec.CommandContext(probeCtx, "sudo", "-k", "-n", "-v").Run()
	if probeCtx.Err() != nil {
		return msg.New(msg.Timeout, "sudo: -v", "no response within %s", cachedTimeout)
	}
	if err == nil {
		return denied
	}
	return nil
}

func authenticate(ctx context.Context, password string, flags ...string) error {
	if password == "" {
		return msg.New(msg.Invalid, "password", "is required")
	}

	verifyCtx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()

	cmd := exec.CommandContext(verifyCtx, "sudo", append(flags, "-S", "-p", "", "-v")...)
	cmd.Stdin = strings.NewReader(password + "\n")
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	if verifyCtx.Err() != nil {
		return msg.New(msg.Timeout, "sudo: -v", "no response within %s", verifyTimeout)
	}
	if strings.Contains(strings.ToLower(string(out)), "incorrect password") {
		return msg.New(msg.Denied, "password", "incorrect")
	}
	return msg.Wrap(msg.Internal, "sudo: -v", "", err)
}
