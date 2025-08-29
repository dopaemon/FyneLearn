package main

import (
	"fmt"
	"time"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Fyne Widget Gallery")

	// --- Entry + Label + Buttons
	entry := widget.NewEntry()
	entry.SetPlaceHolder("Nhập nội dung...")
	label := widget.NewLabel("Kết quả sẽ hiện ở đây")

	btnShow := widget.NewButton("In ra Label", func() {
		label.SetText("Bạn nhập: " + entry.Text)
	})
	btnClear := widget.NewButton("Xóa", func() {
		entry.SetText("")
		label.SetText("Đã xóa nội dung")
	})
	buttons := container.NewGridWithColumns(2, btnShow, btnClear)

	// --- Checkbox
	checkbox := widget.NewCheck("Chọn tôi", func(b bool) {
		if b {
			label.SetText("Checkbox: bật")
		} else {
			label.SetText("Checkbox: tắt")
		}
	})

	// --- Radio
	radio := widget.NewRadioGroup([]string{"A", "B", "C"}, func(val string) {
		label.SetText("Radio chọn: " + val)
	})

	// --- Slider + Progress
	slider := widget.NewSlider(0, 100)
	progress := widget.NewProgressBar()
	slider.OnChanged = func(v float64) {
		progress.SetValue(v / 100.0)
		label.SetText(fmt.Sprintf("Slider %.0f%%", v))
	}

	// --- Select (dropdown)
	selectBox := widget.NewSelect([]string{"Đỏ", "Xanh", "Vàng"}, func(val string) {
		label.SetText("Bạn chọn: " + val)
	})

	// --- List
	list := widget.NewList(
		func() int { return 5 },
		func() fyne.CanvasObject { return widget.NewLabel("item") },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("Item %d", i+1))
		},
	)

	// --- Form
	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Tên", Widget: widget.NewEntry()},
			{Text: "Email", Widget: widget.NewEntry()},
		},
		OnSubmit: func() { dialog.ShowInformation("Form", "Submit thành công", w) },
	}

	// --- Accordion
	acc := widget.NewAccordion(
		widget.NewAccordionItem("Section 1", widget.NewLabel("Nội dung 1")),
		widget.NewAccordionItem("Section 2", widget.NewLabel("Nội dung 2")),
	)

	// --- Toolbar
	tb := widget.NewToolbar(
		widget.NewToolbarAction(nil, func() { dialog.ShowInformation("Toolbar", "Click!", w) }),
		widget.NewToolbarSpacer(),
		widget.NewToolbarAction(nil, func() { w.Close() }),
	)

	// --- Canvas demo (chữ nhật + chữ)
	rect := canvas.NewRectangle(color.NRGBA{R: 200, G: 200, B: 250, A: 255})
	rect.SetMinSize(fyne.NewSize(80, 40))
	txt := canvas.NewText("Canvas Text", color.Black)
	canvasBox := container.NewVBox(rect, txt)

	// --- Tabs gom nhóm
	tabs := container.NewAppTabs(
		container.NewTabItem("Basic", container.NewVBox(entry, buttons, label)),
		container.NewTabItem("Controls", container.NewVBox(checkbox, radio, slider, progress, selectBox)),
		container.NewTabItem("List", list),
		container.NewTabItem("Form", form),
		container.NewTabItem("Accordion", acc),
		container.NewTabItem("Canvas", canvasBox),
	)

	// --- Layout chính
	mainContent := container.NewBorder(tb, nil, nil, nil, tabs)

	w.SetContent(mainContent)
	w.Resize(fyne.NewSize(400, 640))
	w.Show()

	// Auto update progress demo
	go func() {
		for i := 0.0; i <= 1.0; i += 0.01 {
			time.Sleep(50 * time.Millisecond)
			progress.SetValue(i)
		}
	}()

	a.Run()
}
