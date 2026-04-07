package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	focusTime = 25 * 60
	breakTime = 5 * 60
)

func formatTime(totalSeconds int) string {
	var minutes = totalSeconds / 60
	var seconds = totalSeconds % 60
	return fmt.Sprintf("%02v:%02v", minutes, seconds)
}

func main() {
	var myApp = app.New()
	var window = myApp.NewWindow("Pomodoro")

	var timeLeft = focusTime
	var isRunning = false
	var isBreak = false

	var timer = canvas.NewText(formatTime(timeLeft), theme.Color(theme.ColorNameForeground))
	timer.TextSize = 42
	timer.TextStyle = fyne.TextStyle{Bold: true}
	timer.Alignment = fyne.TextAlignCenter

	var updateTimer = func() {
		timer.Text = formatTime(timeLeft)
		var currTheme = myApp.Settings().Theme()
		var currVariant = myApp.Settings().ThemeVariant()
		timer.Color = currTheme.Color(theme.ColorNameForeground, currVariant)
		timer.Refresh()
	}

	var toggleButton *widget.Button
	toggleButton = widget.NewButtonWithIcon("", theme.MediaPlayIcon(), func() {
		if isRunning {
			isRunning = false
			toggleButton.SetIcon(theme.MediaPlayIcon())
		} else {
			isRunning = true
			toggleButton.SetIcon(theme.MediaPauseIcon())
		}
	})

	var skipButton = widget.NewButtonWithIcon("", theme.MediaSkipNextIcon(), func() {
		isBreak = !isBreak
		if isBreak {
			timeLeft = breakTime
		} else {
			timeLeft = focusTime
		}
		isRunning = false
		toggleButton.SetIcon(theme.MediaPlayIcon())
		updateTimer()
	})

	var resetButton = widget.NewButtonWithIcon("", theme.HistoryIcon(), func() {
		isRunning = false
		isBreak = false
		timeLeft = focusTime
		toggleButton.SetIcon(theme.MediaPlayIcon())
		updateTimer()
	})

	go func() {
		for {
			time.Sleep(time.Second)

			if isRunning && timeLeft > 0 {
				timeLeft -= 1
			} else if isRunning {
				isBreak = !isBreak
				if isBreak {
					timeLeft = breakTime
				} else {
					timeLeft = focusTime
				}
				isRunning = false

				fyne.Do(func() {
					toggleButton.SetIcon(theme.MediaPlayIcon())
				})
			}

			fyne.Do(func() {
				updateTimer()
			})
		}
	}()

	var buttonsContainer = container.NewGridWithColumns(3, toggleButton, skipButton, resetButton)

	var mainLayout = container.NewPadded(container.NewVBox(
		timer,
		buttonsContainer))

	window.SetContent(mainLayout)
	window.Resize(fyne.NewSize(160, 80))
	window.SetFixedSize(true)
	window.ShowAndRun()
}
