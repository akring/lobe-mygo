package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReportTitle(t *testing.T) {
	tt := ui.NewTester(view, 480, 320)
	defer tt.Close()
	if err := tt.Focus("Report name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Orders")
	for _, label := range []string{"Include period", "Week", "Copy"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
	}
	if got := tt.Clipboard(); got != "Orders · Week" {
		t.Fatalf("copied %q", got)
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Report") || tt.HasText("Week") {
		t.Fatalf("unexpected state after reset %q", tt.Texts())
	}
}
