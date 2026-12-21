package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/permission"
)

type inspectCheck struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Detail  string `json:"detail,omitempty"`
	Hint    string `json:"hint,omitempty"`
	Skipped bool   `json:"skipped,omitempty"`
}

type inspectReport struct {
	Version  string         `json:"version"`
	Platform string         `json:"platform"`
	Driver   string         `json:"driver"`
	DPI      float64        `json:"dpi_factor"`
	Checks   []inspectCheck `json:"checks"`
	Passed   int            `json:"passed"`
	Failed   int            `json:"failed"`
	OK       bool           `json:"ok"`
	// HowToEnableFullPipeline corrects the common mistaken guidance.
	HowToEnableFullPipeline []string `json:"how_to_enable_full_pipeline"`
}

func (a *App) cmdInspect(args []string) int {
	_ = args
	outDir := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--out" || args[i] == "-o":
			if i+1 >= len(args) {
				fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent inspect [--json] [--out dir]")
				return ExitUsage
			}
			i++
			outDir = args[i]
		case strings.HasPrefix(args[i], "--out="):
			outDir = strings.TrimPrefix(args[i], "--out=")
		case args[i] == "-h" || args[i] == "--help":
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent inspect [--json] [--out dir]")
			fmt.Fprintln(a.opts.Stderr, "")
			fmt.Fprintln(a.opts.Stderr, "Runs a full-pipeline inspection (driver, permissions, display,")
			fmt.Fprintln(a.opts.Stderr, "windows, desktop capture, mouse). Use this to verify a release build.")
			return ExitOK
		case strings.HasPrefix(args[i], "-"):
			fmt.Fprintf(a.opts.Stderr, "unknown flag %q\n", args[i])
			return ExitUsage
		}
	}

	drv := a.opts.NewDriver()
	defer func() { _ = drv.Close() }()
	report := runInspect(context.Background(), drv, outDir)

	if a.opts.JSON {
		if err := writeJSON(a.opts.Stdout, report); err != nil {
			return a.fail(err)
		}
	} else {
		writeInspectHuman(a.opts.Stdout, report)
	}

	if !report.OK {
		return ExitUnavailable
	}
	return ExitOK
}

func runInspect(ctx context.Context, drv driver.Driver, outDir string) inspectReport {
	report := inspectReport{
		Version:  Version,
		Platform: drv.Platform(),
		Driver:   drv.Platform(),
		DPI:      dpi.Default().Factor,
		HowToEnableFullPipeline: []string{
			"WRONG: running a CGO_ENABLED=0 / *-nocgo stub binary and expecting desktop control to work.",
			"RIGHT: use a native CGO build for your OS (release assets without -nocgo), then grant OS permissions.",
			"Build locally: CGO_ENABLED=1 go build -o bin/desktop-agent ./cmd/agent",
			"macOS: enable Accessibility + Screen Recording for the binary in System Settings → Privacy & Security.",
			"Windows: run a normal desktop session; elevated apps may require Administrator.",
			"GitHub Actions: push/PR always runs Windows/macOS integration; Ubuntu is unit/stub-only. The workflow_dispatch toggle only affects manual runs.",
		},
	}

	stub := strings.Contains(drv.Platform(), "stub") || strings.Contains(drv.Platform(), "nocgo")

	// 1) Driver readiness
	if stub {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "driver_readiness",
			OK:     false,
			Detail: "stub/nocgo driver is active; desktop APIs are disabled",
			Hint:   "Rebuild with CGO_ENABLED=1, or download a native release asset (not *-nocgo).",
		})
	} else {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "driver_readiness",
			OK:     true,
			Detail: "native driver ready (" + drv.Platform() + ")",
		})
	}

	// 2) Permissions
	perm := permission.Check()
	if perm.OK {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "permissions",
			OK:     true,
			Detail: fmt.Sprintf("%d checks reported ok on %s", len(perm.Items), perm.Platform),
		})
	} else {
		missing := make([]string, 0)
		hints := make([]string, 0)
		for _, it := range perm.Items {
			if it.Required && !it.Granted {
				missing = append(missing, it.Name)
				if it.PlatformTip != "" {
					hints = append(hints, it.PlatformTip)
				} else if it.Guidance != "" {
					hints = append(hints, it.Guidance)
				}
			}
		}
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "permissions",
			OK:     false,
			Detail: "missing: " + strings.Join(missing, ", "),
			Hint:   strings.Join(hints, " | "),
		})
	}

	// 3) Displays
	displays, err := drv.ListDisplays(ctx)
	if err != nil {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "displays",
			OK:     false,
			Detail: err.Error(),
			Hint:   unsupportedHint(err),
		})
	} else {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "displays",
			OK:     len(displays) > 0,
			Detail: fmt.Sprintf("%d display(s)", len(displays)),
		})
	}

	// 4) Windows
	windows, err := drv.ListWindows(ctx)
	if err != nil {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "windows",
			OK:     false,
			Detail: err.Error(),
			Hint:   unsupportedHint(err),
		})
	} else {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "windows",
			OK:     true,
			Detail: fmt.Sprintf("%d window(s)", len(windows)),
		})
	}

	// 5) Desktop capture
	if len(displays) > 0 {
		img, err := drv.CaptureDisplay(ctx, displays[0].Index, driver.CaptureOptions{})
		if err != nil {
			report.Checks = append(report.Checks, inspectCheck{
				Name:   "desktop_capture",
				OK:     false,
				Detail: err.Error(),
				Hint:   unsupportedHint(err),
			})
		} else {
			b := img.Bounds()
			detail := fmt.Sprintf("%dx%d", b.Dx(), b.Dy())
			if outDir != "" {
				_ = os.MkdirAll(outDir, 0o755)
				path := filepath.Join(outDir, fmt.Sprintf("inspect-desktop-%d.png", time.Now().Unix()))
				if err := saveImage(path, img, "png", 90); err != nil {
					report.Checks = append(report.Checks, inspectCheck{
						Name:   "desktop_capture",
						OK:     false,
						Detail: "capture ok but save failed: " + err.Error(),
					})
				} else {
					report.Checks = append(report.Checks, inspectCheck{
						Name:   "desktop_capture",
						OK:     true,
						Detail: detail + " saved " + path,
					})
				}
			} else {
				report.Checks = append(report.Checks, inspectCheck{
					Name:   "desktop_capture",
					OK:     true,
					Detail: detail,
				})
			}
		}
	} else {
		report.Checks = append(report.Checks, inspectCheck{
			Name:    "desktop_capture",
			OK:      false,
			Skipped: true,
			Detail:  "skipped; no displays",
		})
	}

	// 6) Mouse position
	x, y, err := drv.CursorPosition(ctx)
	if err != nil {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "mouse_position",
			OK:     false,
			Detail: err.Error(),
			Hint:   unsupportedHint(err),
		})
	} else {
		report.Checks = append(report.Checks, inspectCheck{
			Name:   "mouse_position",
			OK:     true,
			Detail: fmt.Sprintf("%d,%d", x, y),
		})
	}

	for _, c := range report.Checks {
		if c.Skipped {
			continue
		}
		if c.OK {
			report.Passed++
		} else {
			report.Failed++
		}
	}
	report.OK = report.Failed == 0
	return report
}

func unsupportedHint(err error) string {
	if err == nil {
		return ""
	}
	if strings.Contains(err.Error(), "unsupported") {
		return "This binary cannot drive the desktop. Use a CGO native build (see How to enable full pipeline)."
	}
	return ""
}

func writeInspectHuman(w io.Writer, report inspectReport) {
	fmt.Fprintf(w, "desktop-agent full-pipeline inspect\n")
	fmt.Fprintf(w, "==================================\n")
	fmt.Fprintf(w, "version:  %s\n", report.Version)
	fmt.Fprintf(w, "platform: %s\n", report.Platform)
	fmt.Fprintf(w, "driver:   %s\n", report.Driver)
	fmt.Fprintf(w, "dpi:      %.2f\n\n", report.DPI)

	for i, c := range report.Checks {
		status := "FAIL"
		if c.Skipped {
			status = "SKIP"
		} else if c.OK {
			status = "PASS"
		}
		fmt.Fprintf(w, "[%d] %-18s %s", i+1, c.Name, status)
		if c.Detail != "" {
			fmt.Fprintf(w, "  %s", c.Detail)
		}
		fmt.Fprintln(w)
		if c.Hint != "" {
			fmt.Fprintf(w, "    hint: %s\n", c.Hint)
		}
	}

	fmt.Fprintln(w)
	fmt.Fprintf(w, "summary: %d passed, %d failed\n", report.Passed, report.Failed)
	if !report.OK {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "How to enable the full pipeline (common mistake called out):")
		for _, line := range report.HowToEnableFullPipeline {
			fmt.Fprintf(w, "  - %s\n", line)
		}
	} else {
		fmt.Fprintln(w, "full pipeline: READY")
	}
}
