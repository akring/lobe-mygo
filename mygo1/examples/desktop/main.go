package main

import (
	"log"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/action"
	"github.com/akring/lobe-mygo/mygo1/pkg/choice"
	"github.com/akring/lobe-mygo/mygo1/pkg/field"
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
)

func view() {
	theme.Apply()
	options := []string{"Day", "Week", "Month"}
	period := ui.NewSignal(0)
	name := ui.NewSignal("")
	includeDate := ui.NewSignal(false)
	title := func() string {
		text := strings.TrimSpace(name.Get())
		if text == "" {
			text = "Report"
		}
		if includeDate.Get() {
			text += " · " + options[period.Get()]
		}
		return text
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(32), s.Gap(16)).Children(func() {
		field.Input(name, field.InputProps{Placeholder: "Report name"}).Label("Report name")
		choice.Checkbox(includeDate, "Include period", choice.CheckboxProps{})
		ui.Show(includeDate, func() {
			action.Segmented(period, options, action.SegmentedProps{})
		})
		ui.Text(title)
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			action.Button("Reset", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
				period.Set(0)
				name.Set("")
				includeDate.Set(false)
			})
			ui.Dynamic(func() { action.CopyButton(title(), action.CopyButtonProps{}) })
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Lobe MyGo", Width: 480, Height: 320, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
