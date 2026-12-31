package guard_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsSensitivePath(t *testing.T) {
	tests := []struct {
		name          string
		path          string
		wantSensitive bool
		wantReasonSub string
	}{
		{name: "exact .env", path: "/app/.env", wantSensitive: true, wantReasonSub: ".env"},
		{name: "uppercase .ENV", path: "/app/.ENV", wantSensitive: true, wantReasonSub: ".env"},
		{name: "flag-prefixed dotenv", path: "--env-file=.env.production", wantSensitive: true, wantReasonSub: ".env.production"},
		{name: "dotenv variant .env.custom", path: "config/.env.custom", wantSensitive: true, wantReasonSub: "dotenv"},
		{name: "private key filename id_ed25519", path: "/home/user/id_ed25519", wantSensitive: true, wantReasonSub: "id_ed25519"},
		{name: "pem extension", path: "/certs/server.PEM", wantSensitive: true, wantReasonSub: ".pem"},
		{name: "aws credentials path", path: "/path/to/home/.aws/credentials", wantSensitive: true, wantReasonSub: "AWS"},
		{name: "ssh config path", path: "/path/to/home/.ssh/config", wantSensitive: true, wantReasonSub: "SSH"},
		{name: "docker config.json", path: "/root/.docker/config.json", wantSensitive: true, wantReasonSub: "Docker"},
		{name: "github cli hosts.yml", path: "/home/user/.config/gh/hosts.yml", wantSensitive: true, wantReasonSub: "GitHub CLI"},
		{name: "gitlab cli config.yml", path: "/home/user/.config/glab-cli/config.yml", wantSensitive: true, wantReasonSub: "GitLab CLI"},
		{name: "azure cli tokens", path: "/home/user/.azure/msal_token_cache.json", wantSensitive: true, wantReasonSub: "Azure CLI"},
		{name: "git config", path: "/path/to/repo/.git/config", wantSensitive: true, wantReasonSub: "Git repository config"},
		{name: "git config backslash dot bypass", path: `a\.git\./config`, wantSensitive: true, wantReasonSub: "Git repository config"},
		{name: "git global config", path: "/home/user/.config/git/config", wantSensitive: true, wantReasonSub: "Git global config"},
		{name: "bare ssh dir", path: "/home/user/.ssh", wantSensitive: true, wantReasonSub: "SSH"},
		{name: "bare gnupg dir", path: "/home/user/.gnupg", wantSensitive: true, wantReasonSub: "GnuPG"},
		{name: "shell startup bashrc", path: "/home/user/.bashrc", wantSensitive: true, wantReasonSub: "Shell startup"},
		{name: "shell startup zshrc", path: "/home/user/.zshrc", wantSensitive: true, wantReasonSub: "Shell startup"},
		{name: "git pre-commit hook", path: "/path/to/repo/.git/hooks/pre-commit", wantSensitive: true, wantReasonSub: "Git hooks"},
		{name: "etc shadow", path: "/etc/shadow", wantSensitive: true, wantReasonSub: "System auth"},
		{name: "normal markdown file", path: "/tmp/checkpoints/proj/main/ctx/checkpoint-1.md", wantSensitive: false},
		{name: "normal go source file", path: "internal/guard/paths.go", wantSensitive: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, reason := guard.IsSensitivePath(tt.path)
			assert.Equal(t, tt.wantSensitive, got)
			if tt.wantSensitive {
				assert.Contains(t, reason, tt.wantReasonSub)
				assert.Contains(t, reason, ": ")
				err := guard.CheckPathAllowed(tt.path)
				require.Error(t, err)
				assert.Contains(t, err.Error(), reason)
			} else {
				require.NoError(t, guard.CheckPathAllowed(tt.path))
			}
		})
	}
}

func TestScanTextForSecrets(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		wantRule string
	}{
		{name: "AWS Access Key", text: "export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE", wantRule: "AWS Access Key"},
		{name: "GitHub Token", text: "token: " + "gh" + "p_1234567890abcdefghijklmnopqrstuvwxyzABCD", wantRule: "GitHub Token"},
		{name: "Slack Bot Token", text: "xox" + "b-123456789012-123456789012-abcdefABCDEF123456789012", wantRule: "Slack Token"},
		{name: "OpenAI Key", text: "sk-" + "proj-1234567890abcdefghij1234567890abcdefghij", wantRule: "OpenAI API Key"},
		{name: "Private Key Header", text: "-----BEGIN OPENSSH PRIVATE KEY-----", wantRule: "Private Key Block"},
		{name: "JWT", text: "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abcdef123456", wantRule: "JSON Web Token"},
		{name: "URI with credentials", text: "postgres://admin:s3cr3t@db.example.com:5432/prod", wantRule: "URI with Credentials"},
		{name: "Age secret key", text: "AGE-SECRET-KEY-1QQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQQ", wantRule: "Age Secret Key"},
		{name: "HTTP Bearer token", text: "Authorization: Bearer synthetic_token_0123456789abcdef", wantRule: "HTTP Bearer Token"},
		{name: "Safe normal text", text: "go test -cover -race ./...", wantRule: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := guard.ScanTextForSecrets(tt.text)
			if tt.wantRule == "" {
				assert.Empty(t, got)
				require.NoError(t, guard.CheckNoSecrets(tt.text))
			} else {
				assert.Contains(t, got, tt.wantRule)
				err := guard.CheckNoSecrets(tt.text)
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantRule+": ")
				redacted := guard.RedactSecretsInString(tt.text)
				assert.Contains(t, redacted, guard.RedactedMask)
			}
		})
	}
}

func TestRedactSecretsTrailingNonWordChars(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		wantOut  string
		wantRule string
	}{
		{
			name:     "GitLab token ending with ==",
			text:     `token="glpat-123456789012345678=="`,
			wantOut:  `token="***REDACTED***"`,
			wantRule: "GitLab Token",
		},
		{
			name:     "GCP API key ending with hyphen",
			text:     "key=AIza1234567890123456789012345678901234- end",
			wantOut:  "key=***REDACTED*** end",
			wantRule: "GCP API Key",
		},
		{
			name:     "HTTP Bearer token ending with ==",
			text:     "Authorization: Bearer synthetic_01234567== next",
			wantOut:  "***REDACTED*** next",
			wantRule: "HTTP Bearer Token",
		},
		{
			name:     "OpenAI key ending with hyphen",
			text:     "sk-proj-1234567890123456789-",
			wantOut:  "***REDACTED***",
			wantRule: "OpenAI API Key",
		},
		{
			name:     "Anthropic key ending with hyphen",
			text:     "sk-ant-api03-1234567890123456789-",
			wantOut:  "***REDACTED***",
			wantRule: "Anthropic API Key",
		},
		{
			name:     "JWT ending with hyphen",
			text:     "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abcdef123-",
			wantOut:  "***REDACTED***",
			wantRule: "JSON Web Token",
		},
		{
			name:     "URI with credentials ending with hyphen inside quotes",
			text:     `"postgres://admin:s3cr3t@db.example.com:5432/prod-"`,
			wantOut:  `"***REDACTED***"`,
			wantRule: "URI with Credentials",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Contains(t, guard.ScanTextForSecrets(tt.text), tt.wantRule)
			assert.Equal(t, tt.wantOut, guard.RedactSecretsInString(tt.text))
		})
	}
}

func TestSanitizeForLog(t *testing.T) {
	payload := map[string]any{
		"user":          "alice",
		"client_secret": "top-secret-value",
		"nested": map[string]any{
			"database_url": "postgres://u:p@localhost/db",
			"note":         "leaked AKIAIOSFODNN7EXAMPLE in string",
		},
	}
	sanitized, ok := guard.SanitizeForLog(payload).(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "alice", sanitized["user"])
	assert.Equal(t, guard.RedactedMask, sanitized["client_secret"])

	nested, ok := sanitized["nested"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, guard.RedactedMask, nested["database_url"])
	assert.Contains(t, nested["note"], guard.RedactedMask)
	assert.NotContains(t, nested["note"], "AKIAIOSFODNN7EXAMPLE")
}

func TestCheckPathAllowed_Symlink(t *testing.T) {
	tmp := t.TempDir()
	sshDir := filepath.Join(tmp, ".ssh")
	require.NoError(t, os.MkdirAll(sshDir, 0o700))
	sshCfg := filepath.Join(sshDir, "config")
	require.NoError(t, os.WriteFile(sshCfg, []byte("Host *"), 0o600))

	safeFile := filepath.Join(tmp, "safe.log")
	require.NoError(t, os.WriteFile(safeFile, []byte("ok"), 0o600))

	linkToSSHFile := filepath.Join(tmp, "benign.log")
	require.NoError(t, os.Symlink(sshCfg, linkToSSHFile))

	linkToSSHDir := filepath.Join(tmp, "dir_link")
	require.NoError(t, os.Symlink(sshDir, linkToSSHDir))

	linkToSafe := filepath.Join(tmp, "safe_link.log")
	require.NoError(t, os.Symlink(safeFile, linkToSafe))

	danglingLink := filepath.Join(tmp, "dangling_env.log")
	require.NoError(t, os.Symlink(filepath.Join(tmp, ".env"), danglingLink))

	loopA := filepath.Join(tmp, "loop_a")
	loopB := filepath.Join(tmp, "loop_b")
	require.NoError(t, os.Symlink(loopB, loopA))
	require.NoError(t, os.Symlink(loopA, loopB))

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "symlink to ssh config denied", path: linkToSSHFile, wantErr: true},
		{name: "flag-prefixed symlink to ssh config denied", path: "--config=" + linkToSSHFile, wantErr: true},
		{name: "dangling symlink to env denied", path: danglingLink, wantErr: true},
		{name: "symlink to ssh dir child denied", path: filepath.Join(linkToSSHDir, "nonexistent_file"), wantErr: true},
		{name: "symlink loop fails closed", path: filepath.Join(loopA, "missing"), wantErr: true},
		{name: "symlink to safe file allowed", path: linkToSafe, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := guard.CheckPathAllowed(tt.path)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDynamicCommandRulesLoaded(t *testing.T) {
	rules := guard.DynamicCommandRules
	assert.Contains(t, rules.TransparentWrappers, "sudo")
	assert.True(t, rules.TransparentWrappers["sudo"].Has("--user"))
	assert.Contains(t, rules.MultiSubcommandCLIs, "git")
	assert.True(t, rules.MultiSubcommandCLIs["git"].ValueFlags.Has("-C"))
	assert.True(t, rules.MultiSubcommandCLIs["gh"].TwoLevelGroups.Has("pr"))
	assert.True(t, rules.MultiSubcommandCLIs["aws"].AnyTwoLevel)
	assert.Contains(t, rules.InlineInterpreters, "bash")
	assert.True(t, rules.InlineInterpreters["bash"].ShortFlags.Has("c"))
	assert.False(t, rules.InlineInterpreters["bash"].ShortFlags.Has("e"))
	assert.True(t, rules.InlineInterpreters["node"].LongFlags.Has("--eval"))
	assert.True(t, rules.InlineInterpreters["node"].LongFlags.Has("--print"))
}
