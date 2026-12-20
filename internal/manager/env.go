package manager

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/cli/envfile"
)

// envKeyPattern is the name of a variable people may set.
var envKeyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// validateEnvKey refuses a name that cannot be an environment variable.
func validateEnvKey(key string) error {
	if envKeyPattern.MatchString(key) {
		return nil
	}
	if key == "" {
		key = "(empty)"
	}
	return fmt.Errorf("Invalid environment variable name: %s", key)
}

// secretKeyPattern is what maskEnvValue treats as a secret: a name mentioning a
// password, secret, token, key or API.
var secretKeyPattern = regexp.MustCompile(`PASSWORD|SECRET|TOKEN|KEY|API`)

// maskEnvValue hides a secret's middle, keeping its first and last two
// characters so an admin can still tell two keys apart.
func maskEnvValue(key, value string) string {
	if value == "" || !secretKeyPattern.MatchString(strings.ToUpper(key)) {
		return value
	}
	if len(value) <= 8 {
		return "********"
	}
	return value[:2] + "********" + value[len(value)-2:]
}

type envCommand struct {
	action string
	key    string
	value  string
}

// parseEnvCommand validates before the caller can initialize an install.
func parseEnvCommand(args []string) (envCommand, error) {
	if len(args) == 0 || (len(args) == 1 && args[0] == "--details") {
		return envCommand{}, nil
	}
	cmd := envCommand{action: strings.ToLower(strings.TrimSpace(args[0]))}
	params := args[1:]
	// Keep the diagnostic flag for fixed-arity actions. After "set", every
	// argument after the key is literal value text.
	if cmd.action != "set" && len(params) > 0 && params[len(params)-1] == "--details" {
		params = params[:len(params)-1]
	}
	switch cmd.action {
	case "list":
		if len(params) != 0 {
			return envCommand{}, inputError("Usage: neorouter env list")
		}
		return cmd, nil
	case "get", "unset":
		if len(params) != 1 {
			return envCommand{}, inputError("Usage: neorouter env " + cmd.action + " <KEY>")
		}
	case "set":
		if len(params) < 2 {
			return envCommand{}, inputError("Usage: neorouter env set <KEY> <VALUE>")
		}
		cmd.value = strings.Join(params[1:], " ")
		if cmd.value == "" {
			return envCommand{}, inputError("Usage: neorouter env set <KEY> <VALUE>")
		}
	default:
		return envCommand{}, inputError("Usage: neorouter env [list|get|set|unset] ...")
	}
	cmd.key = params[0]
	// get reads whatever the file holds, including a hand-edited unusual name;
	// writing or removing one is validated before creating an install.
	if cmd.action != "get" {
		if err := validateEnvKey(cmd.key); err != nil {
			return envCommand{}, inputError(err.Error())
		}
	}
	return cmd, nil
}

// cmdEnv is `neorouter env`. It can edit a .env even when the server
// configuration in it is invalid. The list view masks secret values.
func (m *Manager) cmdEnv(_ context.Context, args []string) error {
	cmd, err := parseEnvCommand(args)
	if err != nil {
		return err
	}
	if err := m.ensureEnvFile(""); err != nil {
		return err
	}
	envFile := m.installPaths().EnvFile
	switch cmd.action {
	case "":
		m.UI.Title("Settings", "Saved in "+envFile)
		m.UI.Blank()
		for _, row := range [][2]string{
			{"env list", "List all settings (secrets masked)"},
			{"env get KEY", "Print one setting"},
			{"env set KEY VALUE", "Change a setting"},
			{"env unset KEY", "Remove a setting"},
		} {
			m.UI.Print("  " + padEndPlain("neorouter "+row[0], 30) + m.UI.Muted(row[1]))
		}
		m.UI.Blank()
		return nil
	case "list":
		values, err := envfile.Load(envFile)
		if err != nil {
			return err
		}
		if len(values) == 0 {
			m.UI.Warn("No .env found at " + envFile)
			return nil
		}
		for _, key := range envfile.SortedKeys(values) {
			fmt.Fprintf(m.Out, "%s=%s\n", key, maskEnvValue(key, values[key]))
		}
		return nil
	case "get":
		values, err := envfile.Load(envFile)
		if err != nil {
			return err
		}
		value, ok := values[cmd.key]
		if !ok {
			return inputError("Key not found: " + cmd.key)
		}
		fmt.Fprintln(m.Out, value)
		return nil
	case "set":
		if err := envfile.Upsert(envFile, cmd.key, cmd.value); err != nil {
			return err
		}
		m.UI.OK(fmt.Sprintf("Set %s in %s", cmd.key, envFile))
		return nil
	case "unset":
		if _, err := envfile.Remove(envFile, cmd.key); err != nil {
			return err
		}
		m.UI.OK(fmt.Sprintf("Removed %s from %s", cmd.key, envFile))
		return nil
	}
	return inputError("Usage: neorouter env [list|get|set|unset] ...")
}

// padEndPlain pads text that carries no color codes.
func padEndPlain(text string, width int) string {
	if len(text) >= width {
		return text
	}
	return text + strings.Repeat(" ", width-len(text))
}
