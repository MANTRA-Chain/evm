package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	sdkserver "github.com/cosmos/cosmos-sdk/server"
)

func TestFlagEnvVar(t *testing.T) {
	require.Equal(t, "EVMD_MEMPOOL_MAX_TXS", flagEnvVar("evmd", sdkserver.FlagMempoolMaxTxs))
}

func TestFlagSetByOperator(t *testing.T) {
	const flag = sdkserver.FlagMempoolMaxTxs
	exe, err := os.Executable()
	require.NoError(t, err)
	envVar := flagEnvVar(filepath.Base(exe), flag)

	testCases := []struct {
		name string
		args []string
		env  string
		want bool
	}{
		{name: "config files only"},
		{name: "flag and value joined", args: []string{"--" + flag + "=-1"}, want: true},
		{name: "flag and value apart", args: []string{"--" + flag, "-1"}, want: true},
		{name: "another flag with the same prefix", args: []string{"--" + flag + "-x=-1"}},
		{name: "environment variable", env: "-1", want: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			args := os.Args
			t.Cleanup(func() { os.Args = args })
			os.Args = append([]string{"evmd", "start"}, tc.args...)
			t.Setenv(envVar, tc.env)

			require.Equal(t, tc.want, flagSetByOperator(flag))
		})
	}
}
