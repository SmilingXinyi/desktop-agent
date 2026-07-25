package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func writeWindowsTable(w io.Writer, list []driver.Window) {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tPID\tTITLE\tBOUNDS\tFOCUSED")
	for _, win := range list {
		fmt.Fprintf(tw, "%s\t%d\t%s\t%dx%d+%d+%d\t%v\n",
			win.ID, win.PID, win.Title,
			win.Bounds.Width, win.Bounds.Height, win.Bounds.X, win.Bounds.Y,
			win.Focused,
		)
	}
	_ = tw.Flush()
}

func writeDisplaysTable(w io.Writer, list []driver.Display) {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "INDEX\tPRIMARY\tBOUNDS")
	for _, d := range list {
		fmt.Fprintf(tw, "%d\t%v\t%dx%d+%d+%d\n",
			d.Index, d.Primary,
			d.Bounds.Width, d.Bounds.Height, d.Bounds.X, d.Bounds.Y,
		)
	}
	_ = tw.Flush()
}
