package cliflag_test

import (
	"bytes"
	"testing"

	"github.com/berquerant/agent-skills/internal/cliflag"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleConfig struct {
	Enabled  bool     `name:"enabled" default:"true" usage:"enable feature"`
	Count    int      `name:"count" default:"10" usage:"item count"`
	Small    int8     `name:"small" default:"5" usage:"small integer"`
	Name     string   `name:"name" default:"default-name" usage:"display name"`
	Items    []string `name:"item" usage:"repeatable item"`
	Ignored  string   `name:"-"`
	Internal map[string]bool
	hidden   string
}

func TestFromFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
		check   func(t *testing.T, cfg sampleConfig)
	}{
		{
			name: "defaults when no flags are provided",
			check: func(t *testing.T, cfg sampleConfig) {
				assert.True(t, cfg.Enabled)
				assert.Equal(t, 10, cfg.Count)
				assert.Equal(t, int8(5), cfg.Small)
				assert.Equal(t, "default-name", cfg.Name)
				assert.Nil(t, cfg.Items)
				assert.Empty(t, cfg.Ignored)
				assert.Nil(t, cfg.Internal)
				assert.Empty(t, cfg.hidden)
			},
		},
		{
			name: "repeatable string array preserves commas without split tag",
			args: []string{"--item", "a,b", "--item", "c", "--count", "42"},
			check: func(t *testing.T, cfg sampleConfig) {
				assert.Equal(t, []string{"a,b", "c"}, cfg.Items)
				assert.Equal(t, 42, cfg.Count)
			},
		},
		{
			name:    "narrow integer overflow returns error",
			args:    []string{"--small", "200"},
			wantErr: `invalid argument "200" for "--small" flag`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
			require.NoError(t, cliflag.RegisterFlags[sampleConfig](fs))
			err := fs.Parse(tt.args)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)

			cfg, err := cliflag.FromFlags[sampleConfig](fs)
			require.NoError(t, err)
			tt.check(t, cfg)
		})
	}
}

func TestResolveWithEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		args    []string
		wantErr string
		check   func(t *testing.T, cfg *sampleConfig)
	}{
		{
			name: "precedence keeps env when flag omitted and overrides env with default flag value",
			env: map[string]string{
				"APP_ENABLED": "false",
				"APP_COUNT":   "99",
				"APP_NAME":    "from-env",
			},
			args: []string{"--enabled=true", "--name=default-name"},
			check: func(t *testing.T, cfg *sampleConfig) {
				assert.True(t, cfg.Enabled, "explicit --enabled=true matching default must override env=false")
				assert.Equal(t, 99, cfg.Count, "unset flag must keep env value")
				assert.Equal(t, "default-name", cfg.Name, "explicit --name matching default must override env")
			},
		},
		{
			name: "invalid env integer returns error",
			env: map[string]string{
				"APP_SMALL": "200",
			},
			wantErr: "out of range",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
			require.NoError(t, cliflag.RegisterFlags[sampleConfig](fs))
			require.NoError(t, fs.Parse(tt.args))

			cfg, err := cliflag.ResolveWithEnv[sampleConfig](fs, "APP_")
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			tt.check(t, cfg)
		})
	}
}

func TestCobraHelpers(t *testing.T) {
	var out, errOut bytes.Buffer
	root := &cobra.Command{
		Use:  "demo",
		Args: cliflag.RejectUnknownSubcommand("sub", "version"),
		RunE: func(_ *cobra.Command, _ []string) error { return nil },
	}
	sub := &cobra.Command{Use: "sub"}
	sub.AddCommand(cliflag.NewVersionCommand())
	root.AddCommand(sub, cliflag.NewVersionCommand())
	cliflag.ConfigureRoot(root, &out, &errOut)

	assert.True(t, root.SilenceUsage)
	assert.True(t, root.SilenceErrors)
	assert.True(t, root.CompletionOptions.DisableDefaultCmd)

	root.SetArgs([]string{"version"})
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), "demo ")

	out.Reset()
	root.SetArgs([]string{"sub", "version"})
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), "demo sub ")

	root.SetArgs([]string{"bogus"})
	err := root.Execute()
	require.ErrorContains(t, err, `unknown subcommand "bogus" (supported: sub, version)`)
	assert.Empty(t, errOut.String(), "SilenceErrors must suppress Cobra stderr printing")
}
