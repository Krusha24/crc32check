package main

import (
	"crc32check/crc"
	"errors"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func verifyFile(file fyne.URIReadCloser, expectedSum string) string {
	defer file.Close()

	fileSum, isValid, err := crc.Verify(file, expectedSum)
	if err != nil {
		if errors.Is(err, crc.ErrInvalidChars) {
			return "Ожидаемая сумма содержит недопустимые символы"
		}
		if errors.Is(err, crc.ErrInvalidLength) {
			return "Ожидаемая сумма должна состоять из 8 символов"
		}
		return fmt.Sprintf("Непредвиденная ошибка: %v", err)
	}

	return fmt.Sprintf("Сумма файла: %08X\nВведенная сумма: %s\nСовпадают ли суммы: %v", fileSum, expectedSum, isValid)
}

func main() {
	a := app.New()
	w := a.NewWindow("CRC-32")
	w.Resize(fyne.NewSize(360, 280))

	expectedEntry := widget.NewEntry()
	expectedEntry.SetPlaceHolder("Например, CBF43926")

	fileLabel := widget.NewLabel("Файл не выбран")
	fileLabel.Wrapping = fyne.TextWrapWord

	resultLabel := widget.NewLabel("")
	resultLabel.Wrapping = fyne.TextWrapWord

	openButton := widget.NewButton("Выбрать файл и проверить", func() {
		openDialog := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if file == nil {
				return
			}

			fileLabel.SetText("Файл: " + file.URI().Name())
			resultLabel.SetText(verifyFile(file, expectedEntry.Text))
		}, w)
		openDialog.Show()
	})

	content := container.NewVBox(
		widget.NewLabel("Введите ожидаемую сумму файла:"),
		expectedEntry,
		openButton,
		fileLabel,
		resultLabel,
	)

	w.SetContent(content)
	w.ShowAndRun()
}
