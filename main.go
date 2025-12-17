package main

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app" 
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)


type purpleTheme struct{}

func (p purpleTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{20, 20, 20, 255} 
	case theme.ColorNamePrimary:
		return color.RGBA{150, 80, 255, 255} 
	case theme.ColorNameButton:
		return color.RGBA{120, 60, 200, 255}
	case theme.ColorNameForeground:
		return color.White
	default:
		return theme.DefaultTheme().Color(name, variant)
	}
}

func (p purpleTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}
func (p purpleTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}
func (p purpleTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

/* ---------- Main App ---------- */

func main() {
	myApp := app.New() 
	myApp.Settings().SetTheme(purpleTheme{})

	myWindow := myApp.NewWindow("Hello Go GUI")
	myWindow.Resize(fyne.NewSize(420, 320))

	/* ---------- Welcome Screen ---------- */

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Enter your name")

	errorLabel := widget.NewLabel("")

	continueBtn := widget.NewButton("Continue", func() {
		if nameEntry.Text == "" {
			errorLabel.SetText("Please enter your name 🙂")
			return
		}
		showHomeScreen(myWindow, myApp, nameEntry.Text)
	})

	welcomeContent := container.NewVBox(
		widget.NewLabelWithStyle("Welcome!", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel("What should we call you?"),
		nameEntry,
		continueBtn,
		errorLabel,
	)

	myWindow.SetContent(container.NewCenter(welcomeContent))

	myWindow.ShowAndRun()
}

/* ---------- Home Screen ---------- */

func showHomeScreen(win fyne.Window, app fyne.App, name string) {
	messageLabel := widget.NewLabel("")

	clickBtn := widget.NewButton("Click Me", func() {
		messageLabel.SetText("So How Do You feel after doing that 😄")
	})

	lightBtn := widget.NewButton("Light Mode", func() {
		app.Settings().SetTheme(theme.LightTheme())
		messageLabel.SetText("Light mode enabled 🌞")
	})

	darkBtn := widget.NewButton("Dark Mode", func() {
		app.Settings().SetTheme(theme.DarkTheme())
		messageLabel.SetText("Dark mode enabled 🌙")
	})

	exitBtn := widget.NewButton("Exit", func() {
		
		showGoodbyeScreen(win, app)
	})

	homeContent := container.NewVBox(
		widget.NewLabelWithStyle(
			"Welcome, "+name,
			fyne.TextAlignCenter,
			fyne.TextStyle{Bold: true},
		),
		clickBtn,
		lightBtn,
		darkBtn,
		messageLabel,
		exitBtn,
	)

	win.SetContent(container.NewCenter(homeContent))
}

/* ---------- Goodbye Screen -------- */

func showGoodbyeScreen(win fyne.Window, app fyne.App) {
	goodbyeLabel := widget.NewLabel("Come again 👋")

	win.SetContent(container.NewCenter(goodbyeLabel))

	go func() {
		time.Sleep(4 * time.Second)
		app.Quit()
	}()
}
