package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jroimartin/gocui"
)

func layout(g *gocui.Gui) error {
	// Create input box
	maxX, maxY := g.Size()
	if v, err := g.SetView("input", 2, maxY-4, maxX-2, maxY-2); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Input"
		v.Editable = true
		v.Wrap = true
		v.Editor = gocui.DefaultEditor
	}

	// Create output box
	if v, err := g.SetView("chat", 2+26, 2, maxX-2, maxY-6); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Chat"
		v.Autoscroll = true
	}

	if v, err := g.SetView("users", 2, 2, 2+24, maxY-6); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Users"
		v.Autoscroll = true
	}
	return nil
}

func submit(g *gocui.Gui, v *gocui.View) error {
	text := v.Buffer()

	// Print to output view
	out, _ := g.View("chat")
	fmt.Fprintf(out, "You entered: %s\n", text)

	// Clear input
	v.Clear()
	v.SetCursor(0, 0)

	return nil
}

func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit
}

func main() {
	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		log.Fatal(err)
	}
	defer g.Close()

	g.SetManagerFunc(layout)

	// Keybindings
	g.SetKeybinding("input", gocui.KeyEnter, gocui.ModNone, submit)
	g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit)
	g.SetKeybinding("", gocui.KeyCtrlU, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
		v, err := g.SetCurrentView("users")
		if err != nil {
			return err
		}

		v.Editable = true
		v.Editor = gocui.DefaultEditor

		fmt.Fprintln(v, "user panal active!!!!")
		return nil
	})

	g.SetKeybinding("", gocui.KeyCtrlI, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
		_, err := g.SetCurrentView("input")
		if err != nil {
			return err
		}
		return nil
	})

	startCursorBlink(g)

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		log.Panicln(err)
	}
}

var cursorVisible = true

func startCursorBlink(g *gocui.Gui) {
	go func() {
		for {
			time.Sleep(500 * time.Millisecond)

			cursorVisible = !cursorVisible

			g.Update(func(g *gocui.Gui) error {
				g.Cursor = cursorVisible
				return nil
			})
		}
	}()
}
