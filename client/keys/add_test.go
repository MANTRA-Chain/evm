package keys_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	evmclient "github.com/cosmos/evm/client"
	"github.com/cosmos/evm/crypto/hd"
	"github.com/cosmos/evm/encoding"
	"github.com/cosmos/evm/server/config"

	"github.com/cosmos/cosmos-sdk/client"
	sdkhd "github.com/cosmos/cosmos-sdk/crypto/hd"
	"github.com/cosmos/cosmos-sdk/crypto/keyring"
	clitestutil "github.com/cosmos/cosmos-sdk/testutil/cli"
)

// TestKeysAddFailedOverwriteKeepsKey checks that when the user confirms
// overwriting a key but the new one can't be created, the existing key stays.
func TestKeysAddFailedOverwriteKeepsKey(t *testing.T) {
	enc := encoding.MakeConfig(config.DefaultEVMChainID)
	mnemonic := strings.Repeat("abandon ", 23) + "art"
	for _, tc := range []struct {
		name, input, err string
		args             []string
	}{
		{"invalid checksum", "y\n" + strings.Repeat("abandon ", 24) + "\n", "Invalid mnenomic", []string{"--recover"}},
		{"invalid path", "y\n" + mnemonic + "\n", "invalid component: notapath", []string{"--recover", "--hd-path=m/notapath"}},
		{"ml_dsa_65 12-word mnemonic", "y\n" + strings.Repeat("abandon ", 11) + "about\n", sdkhd.ErrMlDsa65BIP85Mnemonic.Error(), []string{"--key-type=ml_dsa_65", "--recover"}},
		{"ml_dsa_65 bip44 path", "y\n" + mnemonic + "\n", sdkhd.ErrMlDsa65BIP85Path.Error(), []string{"--key-type=ml_dsa_65", "--recover", "--hd-path=m/44'/60'/0'/0/0"}},
		{"ledger custom path", "y\n", "cannot set custom bip32 path with ledger", []string{"--ledger", "--hd-path=m/44'/60'/0'/0/1"}},
		{"duplicate address", "y\n" + mnemonic + "\n", keyring.ErrDuplicatedAddress.Error(), []string{"--recover"}},
		{"multisig of itself", "y\n", "cannot include the key it replaces", []string{"--multisig=victim,other", "--multisig-threshold=1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kb := keyring.NewInMemory(enc.Codec, hd.EthSecp256k1Option(), func(options *keyring.Options) {
				options.SupportedAlgos = append(slices.Clone(options.SupportedAlgos), sdkhd.MlDsa65)
			})
			add := func(input string, args ...string) error {
				ctx := client.Context{}.WithCodec(enc.Codec).WithKeyring(kb).WithInput(strings.NewReader(input))
				_, err := clitestutil.ExecTestCLICmd(ctx, evmclient.KeyCommands("", true), append([]string{"add"}, args...))
				return err
			}
			require.NoError(t, add("", "victim"))
			require.NoError(t, add(mnemonic+"\n", "other", "--recover"))
			want, err := kb.Key("victim")
			require.NoError(t, err)

			require.ErrorContains(t, add(tc.input, append([]string{"victim"}, tc.args...)...), tc.err)
			got, err := kb.Key("victim")
			require.NoError(t, err, "the existing key was deleted")
			require.Equal(t, want.PubKey.Value, got.PubKey.Value)
		})
	}
}
