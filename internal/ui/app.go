package ui

import (
	"context"
	"log"
	"time"

	"github.com/egoist/mygo"
	nativeui "github.com/egoist/mygo/ui"
	buildinfo "codex-proxy-start"
	"codex-proxy-start/internal/application"
)

type Options struct {
	AutoQuitAfter             time.Duration
	WindowWidth, WindowHeight int
	OnReady                   func(*mygo.Window)
	Activation                <-chan struct{}
}

func RunWithOptions(desktop *application.Desktop, options Options) error {
	m := newModel(desktop)
	m.options = options
	mygo.App.SetName(buildinfo.ProductName)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		m.quitting.Store(true)
		if m.cancel != nil {
			m.cancel()
		}
	})
	mygo.App.OnActivate(func(bool) { m.activateWindow() })
	mygo.App.WhenReady(m.ready)
	return mygo.App.Run()
}

func (m *model) ready() {
	width, height := 460, 420
	key := "proxy-start-controls-v2"
	if m.options.AutoQuitAfter > 0 {
		key = ""
		if m.options.WindowWidth >= 380 {
			width = m.options.WindowWidth
		}
		if m.options.WindowHeight >= 360 {
			height = m.options.WindowHeight
		}
	}
	m.win = mygo.NewWindow(mygo.WindowOptions{Title: buildinfo.ProductName, Width: width, Height: height, MinWidth: 380, MinHeight: 360, StateKey: key, Content: nativeui.View(m.view), BackgroundColor: "#ffffff"})
	if err := m.win.SetIcon(brandIconPNG()); err != nil {
		log.Printf("窗口图标：%v", err)
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: brandIconPNG(), ToolTip: buildinfo.ProductName + " — 点击打开"})
	if err == nil {
		tray.OnClick(m.activateWindow)
		tray.OnRightClick(func() {
			menu := mygo.NewMenu([]*mygo.MenuItem{
				{Label: "打开 " + buildinfo.ProductName, Click: func(*mygo.MenuItem, *mygo.Window) { m.activateWindow() }},
				mygo.Separator(), {Role: mygo.RoleQuit},
			})
			tray.SetMenu(menu)
			tray.PopUpMenu()
			tray.SetMenu(nil)
		})
		mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
	} else {
		log.Printf("托盘不可用：%v", err)
	}
	if m.options.OnReady != nil {
		m.win.OnReadyToShow(func() { m.options.OnReady(m.win) })
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-m.options.Activation:
				mygo.RunOnMain(m.activateWindow)
			case <-tick.C:
				snapshot := m.desktop.Snapshot()
				if !m.quitting.Load() {
					m.win.Update(func() { m.snapshot = snapshot })
				}
			}
		}
	}()
	if m.options.AutoQuitAfter > 0 {
		time.AfterFunc(m.options.AutoQuitAfter, mygo.App.Quit)
	}
}

func (m *model) activateWindow() {
	if m.win == nil || m.quitting.Load() {
		return
	}
	if m.win.IsMinimized() {
		m.win.Restore()
	}
	m.win.Show()
	m.win.Focus()
}
