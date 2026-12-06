package manager

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/cli"
	"github.com/NeoLabs-Systems/neorouter/internal/claudeproxy"
	"github.com/NeoLabs-Systems/neorouter/internal/config"
)

const claudeUsage = "Usage: neorouter claude [install|setup|sync|status|start|stop|restart|serve|uninstall]"

var claudeArgSpecs = map[string]argSpec{
	"install": {
		flags:  []string{"--no-service"},
		valued: []string{"--url", "--key", "--port", "--models", "--subagent-model"},
		usage:  "claude install [--url <url>] [--key <nrt_...>] [--port <port>] [--models <id,...>] [--subagent-model <model>] [--no-service]",
	},
	"sync": {
		valued: []string{"--models"},
		usage:  "claude sync [--models <id,...>]",
	},
	"status":    {usage: "claude status"},
	"start":     {usage: "claude start"},
	"stop":      {usage: "claude stop"},
	"restart":   {usage: "claude restart"},
	"serve":     {usage: "claude serve"},
	"uninstall": {usage: "claude uninstall"},
}

// cmdClaude manages the local Claude Code hybrid routing proxy.
func (m *Manager) cmdClaude(ctx context.Context, args []string) error {
	if len(args) == 0 {
		paths := m.installPaths()
		if exists(paths.ClaudeProxyEnvFile) {
			return m.claudeStatus(ctx)
		}
		m.printClaudeOverview()
		return nil
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	if sub == "--help" || sub == "-h" || sub == "help" {
		m.printClaudeOverview()
		return nil
	}
	if sub == "setup" {
		sub = "install"
	}
	spec, ok := claudeArgSpecs[sub]
	if !ok {
		return inputError(claudeUsage)
	}
	rest := args[1:]
	if slices.Contains(rest, "--help") || slices.Contains(rest, "-h") {
		m.printClaudeOverview()
		return nil
	}
	if err := checkClaudeSubArgs(spec, rest); err != nil {
		return err
	}
	switch sub {
	case "install":
		return m.claudeInstall(ctx, rest)
	case "sync":
		return m.claudeSync(ctx, rest)
	case "status":
		return m.claudeStatus(ctx)
	case "start":
		return m.claudeStart(ctx)
	case "stop":
		return m.claudeStop(ctx)
	case "restart":
		return m.claudeRestart(ctx)
	case "serve":
		return m.claudeServe(ctx)
	case "uninstall":
		return m.claudeUninstall(ctx)
	}
	return inputError(claudeUsage)
}

func checkClaudeSubArgs(spec argSpec, args []string) error {
	refuse := func(problem string) error {
		return inputError(problem + "Usage: neorouter " + spec.usage)
	}
	positional := 0
	for i := 0; i < len(args); i++ {
		name, value, joined := strings.Cut(args[i], "=")
		switch {
		case args[i] == "--details" || slices.Contains(spec.flags, args[i]):
		case slices.Contains(spec.valued, name):
			if !joined && i+1 < len(args) {
				i++
				value = args[i]
			}
			if value == "" || strings.HasPrefix(value, "-") {
				return refuse(name + " needs a value. ")
			}
		case strings.HasPrefix(args[i], "-"):
			return refuse("Unknown option " + args[i] + ". ")
		default:
			positional++
		}
	}
	if positional < spec.min || positional > spec.max {
		return refuse("")
	}
	return nil
}

func (m *Manager) printClaudeOverview() {
	u := m.UI
	u.Title("Claude Code hybrid routing", "Keep your Claude Pro/Max subscription and route other models through NeoRouter.")
	u.Blank()
	for _, row := range [][2]string{
		{"claude install --url <url> --key <nrt_...>", "Configure Claude Code, sync /model and start the local proxy"},
		{"claude sync [--models <id,...>]", "Refresh NeoRouter models in Claude Code's /model picker"},
		{"claude status", "Check the local proxy, settings.json and request counters"},
		{"claude start · stop · restart", "Control the local Claude Code proxy service"},
		{"claude serve", "Run the local proxy in the foreground"},
		{"claude uninstall", "Stop the proxy and restore Claude Code settings"},
	} {
		u.Print("  " + padEndPlain("neorouter "+row[0], 46) + "  " + u.Muted(row[1]))
	}
	u.Blank()
}

func (m *Manager) claudeInstall(ctx context.Context, args []string) error {
	paths := m.installPaths()
	if err := paths.Ensure(); err != nil {
		return err
	}
	cfg, err := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	if err != nil && !os.IsNotExist(err) {
		cfg = claudeproxy.Config{Port: claudeproxy.DefaultPort}
	}

	if rawURL, ok := cli.FlagValue(args, "--url"); ok {
		normalized, nerr := claudeproxy.NormalizeGatewayURL(rawURL)
		if nerr != nil {
			return inputError("Invalid --url: " + nerr.Error())
		}
		cfg.GatewayURL = normalized
	} else if cfg.GatewayURL == "" {
		cfg.GatewayURL = fmt.Sprintf("http://127.0.0.1:%d", m.loadEnvPort())
	}

	if rawPort, ok := cli.FlagValue(args, "--port"); ok {
		port, perr := strconv.Atoi(strings.TrimSpace(rawPort))
		if perr != nil || port < 1 || port > 65535 {
			return inputError("--port must be an integer between 1 and 65535.")
		}
		cfg.Port = port
	}
	if cfg.Port <= 0 {
		cfg.Port = claudeproxy.DefaultPort
	}
	if cfg.Port == m.loadEnvPort() && strings.Contains(cfg.GatewayURL, fmt.Sprintf(":%d", cfg.Port)) {
		return inputError(fmt.Sprintf("Port %d is already used by the NeoRouter gateway; choose another --port.", cfg.Port))
	}

	if rawModels, ok := cli.FlagValue(args, "--models"); ok {
		cfg.Models = splitCommaList(rawModels)
	}
	if subModel, ok := cli.FlagValue(args, "--subagent-model"); ok {
		cfg.SubagentModel = strings.TrimSpace(subModel)
	}

	if rawKey, ok := cli.FlagValue(args, "--key"); ok {
		cfg.APIKey = strings.TrimSpace(rawKey)
	} else if cfg.APIKey == "" {
		if envKey := strings.TrimSpace(m.Getenv("NEOROUTER_API_KEY")); envKey != "" {
			cfg.APIKey = envKey
		}
	}
	if cfg.APIKey == "" && m.UI.Interactive() {
		key, aerr := m.authorizeClaudeDevice(ctx, cfg.GatewayURL)
		if aerr != nil {
			return aerr
		}
		cfg.APIKey = key
	}
	if cfg.APIKey == "" {
		return inputError("A NeoRouter key is required: pass --key <nrt_...> (create one in NeoRouter → API keys or Settings → Connect your apps).")
	}

	if err := cfg.ValidateReady(); err != nil {
		return inputError(err.Error())
	}
	if err := claudeproxy.Save(paths.ClaudeProxyEnvFile, cfg); err != nil {
		return err
	}

	noService := cli.HasFlag(args, "--no-service") || m.inContainer()
	if !noService {
		sm, serr := m.claudeServiceManager(paths)
		if serr != nil {
			return serr
		}
		m.stopClaudeAndWait(ctx, paths, cfg.Port)
		if err := m.UI.RunSteps(true,
			cli.Step{Label: cli.Label{Doing: "Installing local Claude Code proxy", Done: "Installed local Claude Code proxy"}, Run: func() error {
				return sm.Install()
			}},
			cli.Step{Label: cli.Label{Doing: "Checking proxy is answering", Done: "Proxy is answering"}, Run: func() error {
				return m.waitForClaudeProxy(ctx, cfg.Port, 15*time.Second)
			}},
		); err != nil {
			return err
		}
	}

	catalog, fetchErr := claudeproxy.FetchCatalog(ctx, m.claudeCatalogClient(), cfg.GatewayURL, cfg.APIKey)
	picker := claudeproxy.SelectPickerOptions(cfg, catalog)
	settingsPath := config.ClaudeSettingsPath(m.Getenv, m.UserHome)
	if _, err := claudeproxy.ApplySettings(settingsPath, claudeproxy.SettingsOptions{
		ProxyURL:      cfg.ProxyURL(),
		SubagentModel: cfg.SubagentModel,
		Picker:        picker,
	}); err != nil {
		return err
	}

	m.UI.Blank()
	m.UI.OK("Claude Code hybrid routing is ready at " + cfg.ProxyURL())
	m.UI.Info("NeoRouter gateway: " + cfg.GatewayURL)
	m.UI.Info(fmt.Sprintf("Claude Code /model picker: %d NeoRouter model(s) synced in %s", len(picker), settingsPath))
	if fetchErr != nil {
		m.UI.Warn("Could not reach NeoRouter right now to list every model (" + fetchErr.Error() + "). Run `neorouter claude sync` once it is online.")
	}
	m.UI.Note("Opus, Sonnet and Haiku continue using your Claude subscription directly; switch to any NeoRouter model mid-session with `/model`.")
	m.UI.Blank()
	return nil
}

func (m *Manager) claudeSync(ctx context.Context, args []string) error {
	paths := m.installPaths()
	cfg, err := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	if err != nil {
		return err
	}
	if err := cfg.ValidateReady(); err != nil {
		return inputError("Claude Code proxy is not configured yet. Run `neorouter claude install --url <url> --key <nrt_...>` first.")
	}
	if rawModels, ok := cli.FlagValue(args, "--models"); ok {
		cfg.Models = splitCommaList(rawModels)
		if err := claudeproxy.Save(paths.ClaudeProxyEnvFile, cfg); err != nil {
			return err
		}
	}
	catalog, err := claudeproxy.FetchCatalog(ctx, m.claudeCatalogClient(), cfg.GatewayURL, cfg.APIKey)
	if err != nil {
		return fmt.Errorf("could not fetch models from %s: %w", cfg.GatewayURL, err)
	}
	picker := claudeproxy.SelectPickerOptions(cfg, catalog)
	settingsPath := config.ClaudeSettingsPath(m.Getenv, m.UserHome)
	res, err := claudeproxy.ApplySettings(settingsPath, claudeproxy.SettingsOptions{
		ProxyURL:      cfg.ProxyURL(),
		SubagentModel: cfg.SubagentModel,
		Picker:        picker,
	})
	if err != nil {
		return err
	}
	m.UI.Blank()
	m.UI.OK(fmt.Sprintf("Synced %d NeoRouter model(s) into %s (+%d added, -%d removed).", len(picker), settingsPath, res.PickerAdded, res.PickerRemoved))
	m.UI.Blank()
	return nil
}

func (m *Manager) claudeStatus(ctx context.Context) error {
	paths := m.installPaths()
	cfg, err := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	if err != nil {
		return err
	}
	configured := exists(paths.ClaudeProxyEnvFile) || cfg.APIKey != ""
	settingsPath := config.ClaudeSettingsPath(m.Getenv, m.UserHome)
	settingsOK, pickerCount := claudeproxy.InspectSettings(settingsPath, cfg.ProxyURL())
	health, running := fetchClaudeHealth(ctx, cfg.Port)

	serviceActive := false
	if sm, serr := m.claudeServiceManager(paths); serr == nil {
		serviceActive = sm.Active()
	}

	u := m.UI
	u.Blank()
	switch {
	case !configured:
		u.Item("warn", u.Bold("Claude Code hybrid proxy is not set up"), "")
		u.Print("    " + u.Faint("run") + " " + u.Command("neorouter claude install --url <url> --key <nrt_...>"))
		u.Blank()
		return nil
	case running:
		u.Item("ok", u.Bold("Claude Code proxy is running"), cfg.ProxyURL())
	default:
		u.Item("error", u.Bold("Claude Code proxy isn't running"), cfg.ProxyURL())
		u.Print("    " + u.Faint("run") + " " + u.Command("neorouter claude start"))
	}

	u.Section("Details")
	gatewayLabel := cfg.GatewayURL
	if gatewayLabel == "" {
		gatewayLabel = "(not set)"
	}
	settingsState := "not configured"
	if settingsOK {
		settingsState = fmt.Sprintf("pointing at proxy (%d picker models)", pickerCount)
	}
	rows := [][2]string{
		{"Proxy URL", cfg.ProxyURL()},
		{"NeoRouter gateway", gatewayLabel},
		{"Background service", messageIf(serviceActive, "active", "inactive")},
		{"Claude settings", settingsState},
		{"Settings file", settingsPath},
		{"Proxy config", paths.ClaudeProxyEnvFile},
	}
	if running {
		rows = append(rows,
			[2]string{"Anthropic passthrough", strconv.FormatInt(health.AnthropicRequests, 10) + " req"},
			[2]string{"NeoRouter routed", strconv.FormatInt(health.NeoRouterRequests, 10) + " req"},
			[2]string{"History sanitized", strconv.FormatInt(health.SanitizedRequests, 10) + " req"},
		)
	}
	for _, row := range rows {
		u.Print("  " + cli.PadEnd(u.Faint(row[0]), 24) + row[1])
	}
	u.Blank()
	return nil
}

func (m *Manager) claudeDoctorCheck(ctx context.Context, paths config.Paths) doctorCheck {
	cfg, err := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	if err != nil || cfg.ValidateReady() != nil {
		return doctorCheck{
			label:   "Claude Code proxy",
			message: "Configuration in " + paths.ClaudeProxyEnvFile + " is incomplete",
			action:  "neorouter claude install",
		}
	}
	if _, ok := fetchClaudeHealth(ctx, cfg.Port); !ok {
		return doctorCheck{
			label:   "Claude Code proxy",
			message: fmt.Sprintf("Not answering on 127.0.0.1:%d", cfg.Port),
			action:  "neorouter claude start",
		}
	}
	settingsPath := config.ClaudeSettingsPath(m.Getenv, m.UserHome)
	if configured, _ := claudeproxy.InspectSettings(settingsPath, cfg.ProxyURL()); !configured {
		return doctorCheck{
			label:   "Claude Code proxy",
			message: "Claude settings.json does not point at " + cfg.ProxyURL(),
			action:  "neorouter claude sync",
		}
	}
	return doctorCheck{
		ok:      true,
		label:   "Claude Code proxy",
		message: "Answering at " + cfg.ProxyURL(),
	}
}
