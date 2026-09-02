package app

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/version"
)

func logStartup(logger *slog.Logger, cfg config.Config, routes []string) {
	printStartupBanner(cfg, routes)
	if isDevLog(cfg) {
		return
	}
	logger.Info("server starting",
		slog.String("env", string(cfg.Env)),
		slog.String("version", version.String()),
		slog.String("db_path", cfg.DBPath),
		slog.Any("routes", routes),
	)
}

func printStartupBanner(cfg config.Config, routes []string) {
	lines := []string{
		centerBannerLine(ansiBold+cfg.Name+ansiReset+" ("+string(cfg.Env)+")", 48),
		"",
		bannerHeading("Configuration"),
		fmt.Sprintf("listen: %s", cfg.HTTPBaseURL()),
		fmt.Sprintf("database: %s", cfg.DBPath),
		fmt.Sprintf("storage: %s", cfg.Store.LocalPath),
		fmt.Sprintf("paseto_key: %s", config.MaskSecret(cfg.Paseto.SecretKey)),
		"",
		bannerHeading("Routes"),
	}
	for _, r := range routes {
		lines = append(lines, "  "+r)
	}
	printBox(lines)
}

func printBox(lines []string) {
	innerWidth := 48
	for _, line := range lines {
		if l := len(stripANSI(line)); l > innerWidth {
			innerWidth = l
		}
	}
	top := ansiCyan + strings.Repeat("=", innerWidth+4) + ansiReset
	writeStdout("\n%s\n", top)
	for _, line := range lines {
		vis := len(stripANSI(line))
		padding := innerWidth - vis
		if padding < 0 {
			padding = 0
		}
		writeStdout("%s| %s%s |%s\n", ansiCyan, line, strings.Repeat(" ", padding), ansiReset)
	}
	writeStdout("%s\n\n", top)
}

func bannerHeading(title string) string {
	return ansiBold + title + ansiReset
}

func centerBannerLine(line string, width int) string {
	vis := len(stripANSI(line))
	padding := width - vis
	if padding < 0 {
		return line
	}
	left := padding / 2
	right := padding - left
	return strings.Repeat(" ", left) + line + strings.Repeat(" ", right)
}

func stripANSI(s string) string {
	var b strings.Builder
	esc := false
	for _, r := range s {
		if r == '\033' {
			esc = true
			continue
		}
		if esc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				esc = false
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
