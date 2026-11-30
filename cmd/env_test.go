package cmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joansgarcia/trace/cmd"
)

func TestServeDirPrecedence(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		serveHealthy(t)

		assertLocked(t, "trace_data")
	})

	t.Run("env over default", func(t *testing.T) {
		envDir := filepath.Join(t.TempDir(), "env")
		t.Setenv(cmd.EnvPrefix+"DIR", envDir)

		serveHealthy(t)

		assertLocked(t, envDir)
	})

	t.Run("flag over env", func(t *testing.T) {
		envDir, flagDir := filepath.Join(t.TempDir(), "env"), filepath.Join(t.TempDir(), "flag")
		t.Setenv(cmd.EnvPrefix+"DIR", envDir)

		serveHealthy(t, "--dir="+flagDir)

		assertLocked(t, flagDir)
	})
}

func TestServeRejectsInvalidIngestLimits(t *testing.T) {
	for _, arg := range []string{"--ingest-rate-limit=0", "--ingest-rate-limit=-1", "--ingest-max-pending=0"} {
		t.Run(arg, func(t *testing.T) {
			_, err := execute("serve", "--http="+findFreeAddr(t), arg)

			if err == nil {
				t.Errorf("error = nil, want one for %s", arg)
			}
		})
	}
}

func TestServeRejectsInvalidTrustedProxies(t *testing.T) {
	for _, proxy := range []string{"10.0.0.1", "10.0.0.0/33", "proxy"} {
		t.Run(proxy, func(t *testing.T) {
			_, err := execute("serve", "--http="+findFreeAddr(t), "--trusted-proxies="+proxy)

			if err == nil || !strings.Contains(err.Error(), proxy) {
				t.Errorf("error = %v, want one naming %q", err, proxy)
			}
		})
	}
}

func TestServeRejectsInvalidEnv(t *testing.T) {
	t.Setenv(cmd.EnvPrefix+"SHUTDOWN_TIMEOUT", "soon")

	_, err := execute("serve", "--http="+findFreeAddr(t))

	if want := cmd.EnvPrefix + "SHUTDOWN_TIMEOUT"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want one naming %s", err, want)
	}
}

func assertLocked(t *testing.T, dir string) {
	t.Helper()

	if _, err := os.Stat(filepath.Join(dir, ".lock")); err != nil {
		t.Errorf("serve did not take %s as data directory: %v", dir, err)
	}
}
