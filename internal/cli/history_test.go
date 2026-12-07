package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestHistoryTableAlignsRowsAroundDetails(t *testing.T) {
	rows := []historyRow{
		{
			line:    "4\t08:30:00\t09:30:00\t01:00:00\t00:00:00\tlearning\tRust book\n",
			details: []string{"  Focus: full\n"},
		},
		{line: "5\t10:00:00\t14:20:00\t03:35:00\t00:45:00\tdev\tRelease 1.4\n"},
	}
	var out bytes.Buffer

	if err := writeHistoryTable(&out, rows); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(out.String(), "\n")
	want := strings.Index(lines[0], "TASK")

	for _, check := range []struct{ line, task string }{
		{lines[1], "Rust book"},
		{lines[3], "Release 1.4"},
	} {
		if got := strings.Index(check.line, check.task); got != want {
			t.Errorf("%s starts at column %d, want %d:\n%s", check.task, got, want, out.String())
		}
	}

	if lines[2] != "  Focus: full" {
		t.Errorf("details not kept under their task:\n%s", out.String())
	}
}
