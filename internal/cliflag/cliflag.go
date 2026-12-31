package cliflag

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/structconfig"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// RegisterFlags registers T's structconfig-tagged fields as pflags on fs.
// Call this while building a cobra.Command so --help and parsing share one source of truth.
func RegisterFlags[T any](fs *pflag.FlagSet, opts ...structconfig.Option) error {
	sc := structconfig.New[T](opts...)
	return sc.SetFlags(fs)
}

// FromFlags populates a new T from a pre-parsed pflag.FlagSet without reading environment variables.
// Call this inside a cobra.Command's RunE after Cobra has parsed flags.
func FromFlags[T any](fs *pflag.FlagSet, opts ...structconfig.Option) (T, error) {
	var cfg T
	sc := structconfig.New[T](opts...)
	if err := sc.FromFlags(&cfg, fs); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// ResolveWithEnv resolves T from a pre-parsed pflag.FlagSet with precedence:
// default tag < environment variable (prefixed with envPrefix) < explicitly changed CLI flag.
//
// Unlike structconfig.NewConfigWithMerge, this helper expects flags to be registered
// and parsed beforehand (e.g. by Cobra) and applies only fs.Changed fields on top of
// the env-merged config so passing --flag=<default> still overrides a non-default env var.
func ResolveWithEnv[T any](fs *pflag.FlagSet, envPrefix string) (*T, error) {
	sc := structconfig.New[T](structconfig.WithEnvPrefix(envPrefix))

	var cfg T
	if err := sc.FromDefault(&cfg); err != nil {
		return nil, err
	}
	if err := sc.FromEnv(&cfg); err != nil {
		return nil, err
	}

	var fromFlags T
	if err := sc.FromFlags(&fromFlags, fs); err != nil {
		return nil, err
	}
	if err := applyChangedFlags(&cfg, &fromFlags, fs); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func applyChangedFlags[T any](dst, fromFlags *T, fs *pflag.FlagSet) error {
	typ, err := structconfig.NewType(*dst, "")
	if err != nil {
		return err
	}
	dstVal := reflect.ValueOf(dst).Elem()
	srcVal := reflect.ValueOf(fromFlags).Elem()
	for _, field := range typ.Fields() {
		name, ok := field.Tag().Name()
		if !ok || !fs.Changed(name) {
			continue
		}
		target := dstVal.FieldByName(field.Name())
		if target.IsValid() && target.CanSet() {
			target.Set(srcVal.FieldByName(field.Name()))
		}
	}
	return nil
}

// ConfigureRoot applies consistent runtime defaults to a root cobra.Command:
// callers control error/usage formatting, Cobra's default completion command is disabled,
// and stdout/stderr streams default to os.Stdout/os.Stderr when nil.
func ConfigureRoot(cmd *cobra.Command, out, errOut io.Writer) {
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	cmd.CompletionOptions.DisableDefaultCmd = true
	cmd.SetOut(out)
	cmd.SetErr(errOut)
}

// NewVersionCommand constructs a standard "version" subcommand that prints build metadata
// labeled with its parent command's full CommandPath (or its own when standalone).
func NewVersionCommand() *cobra.Command {
	return NewVersionCommandWithName("")
}

// NewVersionCommandWithName constructs a "version" subcommand using displayName when
// non-empty and the command has no parent prefix override, or the parent's CommandPath otherwise.
func NewVersionCommandWithName(displayName string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version and build metadata",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			name := strings.TrimSpace(displayName)
			if name == "" {
				name = cmd.CommandPath()
				if parent := cmd.Parent(); parent != nil {
					name = parent.CommandPath()
				}
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s\n", buildinfo.Get().Format(name))
			return err
		},
	}
}

// NewHelpCommand constructs an explicit "help" subcommand so nested command trees
// (where Cobra does not auto-install a default help command) handle `<parent> help`
// and `<parent> help <subcommand>` consistently with root commands.
func NewHelpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "help [command]",
		Short: "Help about any command",
		RunE: func(cmd *cobra.Command, args []string) error {
			parent := cmd.Parent()
			if parent == nil {
				return cmd.Help()
			}
			if len(args) == 0 {
				return parent.Help()
			}
			target, _, err := parent.Find(args)
			if err != nil {
				return err
			}
			return target.Help()
		},
	}
}

// RejectUnknownSubcommand returns a cobra.PositionalArgs validator that rejects any
// positional argument as an unknown subcommand, listing the supported names.
// Use this on parent commands that also define RunE so invalid subcommands do not
// surface as generic argument-count errors.
func RejectUnknownSubcommand(supported ...string) cobra.PositionalArgs {
	list := strings.Join(supported, ", ")
	return func(_ *cobra.Command, args []string) error {
		if len(args) == 0 {
			return nil
		}
		return fmt.Errorf("unknown subcommand %q (supported: %s)", args[0], list)
	}
}
