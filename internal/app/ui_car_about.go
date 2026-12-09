package app

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed car_about_assets/account.jpg
var carAccountImage []byte

//go:embed car_about_assets/reward.jpg
var carRewardImage []byte

//go:embed car_about_assets/icon.png
var carIconImage []byte

var carAboutImagesOnce sync.Once
var carAccountQR, carRewardQR, carAboutIcon ui.ImageSource

func ensureCarAboutImages() {
	carAboutImagesOnce.Do(func() {
		carAccountQR, _ = ui.DecodeImage(carAccountImage)
		carRewardQR, _ = ui.DecodeImage(carRewardImage)
		carAboutIcon, _ = ui.DecodeImage(carIconImage)
	})
}

// carAbout keeps the upstream project and the car edition clearly attributed.
func (a *app) carAbout(c *ui.Context, p palette) {
	ensureCarAboutImages()
	ui.Column(c).Padding(28, 24, 28, 24).Gap(16).AlignItems(ui.Center).Children(func() {
		if carAboutIcon != nil {
			ui.Image(c, carAboutIcon).Size(64, 64).Fit(ui.Contain).Label("MyGo Music")
		}
		ui.Text(c, "MyGo Music").FontSize(24).FontWeight(700)
		ui.Textf(c, "%s · %s (#%d)", T("Car edition"), mygo.App.Version(), carVersionCode).FontSize(13).TextColor(p.muted)
		ui.Text(c, T("Ported from MyGo Music to Android car systems. Thanks to original author egoist and all contributors.")).FontSize(14).TextColor(p.muted).LineHeight(1.5).TextAlign(ui.Center)
		ui.Column(c).WidthPercent(100).Padding(14, 16).Gap(10).Radius(14).Background(p.surface).Border(0.5, p.rim).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, T("Online Update")).FontSize(14).FontWeight(600)
					ui.Text(c, a.carUpdateStatusText()).FontSize(12).TextColor(p.muted).SingleLine()
				})
				updateLabel := T("Check for Updates")
				if a.carUpdate.hasUpdate {
					updateLabel = T("Download & Install")
				} else if a.carUpdate.checking {
					updateLabel = T("Checking…")
				}
				if pillButton(c.Key("car-update-btn"), iconRefresh, updateLabel, p.accent, p.onAccent).Disabled(a.carUpdate.checking).Clicked() {
					if a.carUpdate.hasUpdate {
						a.carUpdate.dialogOpen = true
					} else {
						a.checkCarUpdates(true)
					}
				}
			})
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, T("Check for Updates Automatically")).FontSize(13).TextColor(p.muted).Grow(1)
				autoOn := a.settings.autoCheckCarUpdates()
				if ui.Switch(c.Key("car-auto-updates"), &autoOn).Label(T("Check for Updates Automatically")).Changed() {
					v := autoOn
					a.settings.CarAutoCheckUpdates = &v
					a.changed()
				}
			})
		})
		ui.Row(c).WidthPercent(100).Wrap().Gap(8).Justify(ui.Center).Children(func() {
			if ui.Button(c.Key("about-upstream"), T("Original author")).Width(140).Clicked() {
				_ = mygo.Shell.OpenExternal("https://github.com/egoist/mygo-music")
			}
			if ui.Button(c.Key("about-source"), T("Source code")).Width(140).Clicked() {
				_ = mygo.Shell.OpenExternal("https://github.com/benabcben/mygo-music-n7")
			}
			if ui.Button(c.Key("about-disclaimer"), T("Disclaimer")).Width(140).Clicked() {
				a.carUpdate.disclaimerOpen = true
				a.carUpdate.disclaimerRequired = false
			}
			ui.Button(c.Key("about-guide"), T("User guide")).Width(140).Disabled(true)
		})
		carReward(c, p)
		ui.Text(c, T("Based on the open source MyGo Music · AGPL-3.0")).FontSize(12).TextColor(p.muted).TextAlign(ui.Center)
	})
}

func carReward(c *ui.Context, p palette) {
	ui.Row(c).Gap(12).AlignItems(ui.Start).Justify(ui.Center).Children(func() {
		carAboutCode(c, carAccountQR, T("WeChat account"), T("Search WeChat for bieji"), p)
		carAboutCode(c, carRewardQR, T("Buy me a coffee"), T("Scan with WeChat to support"), p)
	})
}

func carAboutCode(c *ui.Context, image ui.ImageSource, label, subtitle string, p palette) {
	ui.Column(c).Width(150).Padding(10, 10, 12, 10).Gap(5).Radius(14).Background(p.hover).AlignItems(ui.Center).Children(func() {
		if image != nil {
			ui.Box(c).Size(130, 130).Background(ui.Hex("#ffffff")).Center().Children(func() {
				ui.Image(c, image).Size(130, 130).Fit(ui.Contain).Label(label)
			})
		}
		ui.Text(c, label).FontSize(13).FontWeight(500).TextColor(p.text)
		ui.Text(c, subtitle).FontSize(11).TextColor(p.muted)
	})
}
