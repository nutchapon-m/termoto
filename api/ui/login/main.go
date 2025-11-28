package main

import (
	"fmt"
	"log"

	"github.com/jroimartin/gocui"
)

func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	// panel size
	w := 40
	h := 13

	// center location
	x0 := (maxX / 2) - (w / 2)
	y0 := (maxY / 2) - (h / 2)
	x1 := x0 + w
	y1 := y0 + h

	// Panel
	if v, err := g.SetView("panel", x0, y0, x1, y1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " Login "
		v.Frame = true
	}

	// Username label
	if v, err := g.SetView("user_label", x0+2, y0+1, x0+12, y0+3); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Frame = false
		fmt.Fprint(v, "Username:")
	}

	// Username input
	if v, err := g.SetView("username", x0+12, y0+1, x1-2, y0+3); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Editable = true
		v.Editor = gocui.DefaultEditor
	}

	// Password label
	if v, err := g.SetView("pass_label", x0+2, y0+4, x0+12, y0+6); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Frame = false
		fmt.Fprint(v, "Password:")
	}

	// Password input
	if v, err := g.SetView("password", x0+12, y0+4, x1-2, y0+6); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Editable = true
		v.Editor = gocui.DefaultEditor
	}

	// Login Button
	if v, err := g.SetView("login_btn", x0+12, y0+8, x0+28, y0+10); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Frame = true
		fmt.Fprint(v, "  Login  ")
	}

	// focus first time
	if g.CurrentView() == nil {
		v, _ := g.SetCurrentView("username")
		v.BgColor = gocui.ColorBlue
	}

	return nil
}

func submit(g *gocui.Gui, v *gocui.View) error {
	userView, _ := g.View("username")
	passView, _ := g.View("password")

	username := userView.Buffer()
	password := passView.Buffer()

	msg := fmt.Sprintf("Login clicked!\nUsername: %sPassword: %s", username, password)

	// Show output
	if ov, err := g.SetView("result", 2, 2, 50, 10); err == nil || err == gocui.ErrUnknownView {
		ov.Clear()
		fmt.Fprint(ov, msg)
	}

	return nil
}

func nextField(g *gocui.Gui, v *gocui.View) error {
	switch v.Name() {
	case "username":
		g.Update(func(g *gocui.Gui) error {
			v, _ := g.View("username")
			v.BgColor = gocui.ColorDefault
			return nil
		})
		v, _ := g.SetCurrentView("password")
		v.BgColor = gocui.ColorBlue
	case "password":
		g.Update(func(g *gocui.Gui) error {
			v, _ := g.View("password")
			v.BgColor = gocui.ColorDefault
			return nil
		})
		v, _ := g.SetCurrentView("login_btn")
		v.BgColor = gocui.ColorBlue
	case "login_btn":
		g.Update(func(g *gocui.Gui) error {
			v, _ := g.View("login_btn")
			v.BgColor = gocui.ColorDefault
			return nil
		})
		v, _ := g.SetCurrentView("username")
		v.BgColor = gocui.ColorBlue
	}
	return nil
}

func buttonClick(g *gocui.Gui, v *gocui.View) error {
	return submit(g, v)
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

	// Enter submits when in login button or password
	g.SetKeybinding("password", gocui.KeyEnter, gocui.ModNone, submit)
	g.SetKeybinding("login_btn", gocui.KeyEnter, gocui.ModNone, buttonClick)
	g.SetKeybinding("login_btn", gocui.KeySpace, gocui.ModNone, buttonClick)

	// Tab navigation
	g.SetKeybinding("username", gocui.KeyTab, gocui.ModNone, nextField)
	g.SetKeybinding("password", gocui.KeyTab, gocui.ModNone, nextField)
	g.SetKeybinding("login_btn", gocui.KeyTab, gocui.ModNone, nextField)

	// Quit
	g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit)

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		log.Panicln(err)
	}
}

