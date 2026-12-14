package desktop

import (
	_ "embed"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed tray-template.png
var trayTemplateIcon []byte

//go:embed tray-colour.png
var trayColourIcon []byte

func addTray(app *application.App, s *panel) {
	menu := app.NewMenu()
	menu.Add("Show centered").OnClick(func(*application.Context) { s.logger.Info("tray menu show centered"); s.show(Center) })
	menu.Add("Show on the side").OnClick(func(*application.Context) { s.logger.Info("tray menu show on the side"); s.show(Slab) })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) {
		s.logger.Info("tray quit clicked")
		app.Quit()
	})

	tray := app.SystemTray.New()
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(trayTemplateIcon)
	} else {
		tray.SetIcon(trayColourIcon)
	}
	tray.SetTooltip("Draft")
	tray.SetMenu(menu)
	tray.OnClick(func() {
		s.logger.Info("tray left click")
		s.showLast()
	})
	tray.OnRightClick(tray.OpenMenu)
}
