package main

import (
	"fmt"
	"image/color"
	"strings"

	portutil "killProcess/internal/port"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var (
	bg          = color.NRGBA{R: 237, G: 241, B: 244, A: 255}
	surface     = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	softSurface = color.NRGBA{R: 247, G: 250, B: 252, A: 255}
	rowSelected = color.NRGBA{R: 236, G: 247, B: 249, A: 255}
	border      = color.NRGBA{R: 207, G: 216, B: 223, A: 255}
	softBorder  = color.NRGBA{R: 224, G: 231, B: 237, A: 255}
)

type uiState struct {
	window fyne.Window

	portEntry *widget.Entry
	status    *widget.Label

	portCell   *widget.Label
	pidCell    *widget.Label
	nameCell   *widget.Label
	parentCell *widget.Label
	stateCell  *widget.Label

	processName *widget.Label
	commandPath *widget.Label
	parentName  *widget.Label
	parentPID   *widget.Label
	hint        *widget.Label
	killButton  *widget.Button
	treeButton  *widget.Button
	current     *portutil.LookupResult
}

func main() {
	a := app.NewWithID("dev.kill-process")
	a.Settings().SetTheme(portTheme{})

	w := a.NewWindow("Kill Process")
	w.SetIcon(appIcon)
	w.Resize(fyne.NewSize(1180, 720))
	w.CenterOnScreen()
	w.SetContent(buildUI(w))
	w.ShowAndRun()
}

func buildUI(w fyne.Window) fyne.CanvasObject {
	state := &uiState{window: w}

	header := state.buildHeader()
	query := state.buildQueryBar()
	left := state.buildResultPanel()
	right := state.buildDetailPanel()
	actions := state.buildActionBar()

	split := container.NewHSplit(left, right)
	split.Offset = 0.72

	body := container.NewBorder(
		container.NewVBox(header, query),
		actions,
		nil,
		nil,
		split,
	)
	return panel(bg, bg, container.NewPadded(body))
}

// newFixedHeight wraps content so its minimum height is exactly h pixels.
func newFixedHeight(h float32, content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(newFixedSpacer(0, h), content)
}

// newFixedWidth wraps content so its minimum width is exactly w pixels.
func newFixedWidth(w float32, content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(newFixedSpacer(w, 0), content)
}

func (s *uiState) buildHeader() fyne.CanvasObject {
	title := widget.NewLabel("Kill Process")
	title.TextStyle = fyne.TextStyle{Bold: true}

	subtitle := widget.NewLabel("端口占用检测与进程清理")
	s.status = newStatusLabel("● 已就绪")
	statusBox := panel(color.NRGBA{R: 238, G: 247, B: 241, A: 255}, color.NRGBA{R: 191, G: 223, B: 200, A: 255}, s.status)

	row := container.NewBorder(
		nil,
		nil,
		container.NewHBox(title, subtitle),
		statusBox,
		layout.NewSpacer(),
	)
	return newFixedHeight(40, row)
}

func (s *uiState) buildQueryBar() fyne.CanvasObject {
	s.portEntry = widget.NewEntry()
	s.portEntry.SetPlaceHolder("请输入端口号，例如 9010")
	s.portEntry.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	s.portEntry.OnSubmitted = func(_ string) {
		s.lookup()
	}

	queryButton := widget.NewButtonWithIcon("查询", theme.SearchIcon(), s.lookup)
	queryButton.Importance = widget.HighImportance
	clearButton := widget.NewButtonWithIcon("清空", theme.ContentClearIcon(), s.clear)

	inputLine := container.NewBorder(
		nil,
		nil,
		nil,
		container.NewHBox(queryButton, clearButton),
		s.portEntry,
	)

	return panel(softSurface, border, container.NewVBox(
		newFieldLabel("查询端口"),
		inputLine,
	))
}

func (s *uiState) buildResultPanel() fyne.CanvasObject {
	s.portCell = newTableCell("-")
	s.pidCell = newTableCell("-")
	s.nameCell = newTableCell("-")
	s.parentCell = newTableCell("-")
	s.stateCell = newTableCell("-")

	// 用固定宽度列代替 Grid，避免内容变化时列宽重算导致界面抖动
	colPort := newFixedWidth(70, newColumnLabel("端口"))
	colPID := newFixedWidth(70, newColumnLabel("PID"))
	colName := newFixedWidth(160, newColumnLabel("进程名称"))
	colParent := newFixedWidth(80, newColumnLabel("父进程"))
	colState := newFixedWidth(60, newColumnLabel("状态"))
	headerRow := container.NewPadded(container.NewHBox(colPort, colPID, colName, colParent, colState))

	cellPort := newFixedWidth(70, s.portCell)
	cellPID := newFixedWidth(70, s.pidCell)
	cellName := newFixedWidth(160, s.nameCell)
	cellParent := newFixedWidth(80, s.parentCell)
	cellState := newFixedWidth(60, s.stateCell)
	resultRow := container.NewStack(
		coloredRect(rowSelected, color.NRGBA{R: 189, G: 223, B: 231, A: 255}),
		container.NewPadded(container.NewHBox(cellPort, cellPID, cellName, cellParent, cellState)),
	)

	s.hint = widget.NewLabel("输入端口并查询后，这里会显示占用该端口的进程。")
	s.hint.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		container.NewBorder(nil, nil, newPanelTitle("占用列表"), widget.NewLabel("单端口查询"), layout.NewSpacer()),
		widget.NewSeparator(),
		headerRow,
		resultRow,
		layout.NewSpacer(),
		panel(color.NRGBA{R: 251, G: 252, B: 253, A: 255}, softBorder, newFixedHeight(50, s.hint)),
	)
	return panel(surface, border, content)
}

func (s *uiState) buildDetailPanel() fyne.CanvasObject {
	s.processName = newValueLabel("-")
	s.processName.Wrapping = fyne.TextWrapBreak
	s.commandPath = newMonoLabel("-")
	s.commandPath.Wrapping = fyne.TextWrapBreak
	s.parentName = newValueLabel("-")
	s.parentName.Wrapping = fyne.TextWrapBreak
	s.parentPID = newMonoLabel("-")

	content := container.NewVBox(
		newPanelTitle("详情"),
		newFieldLabel("进程"),
		panel(softSurface, softBorder, s.processName),
		newFieldLabel("命令 / 路径"),
		panel(color.NRGBA{R: 251, G: 252, B: 253, A: 255}, softBorder, s.commandPath),
		newFieldLabel("父进程"),
		s.parentName,
		s.parentPID,
		layout.NewSpacer(),
	)
	return panel(surface, border, content)
}

func (s *uiState) buildActionBar() fyne.CanvasObject {
	s.killButton = widget.NewButtonWithIcon("终止进程", theme.DeleteIcon(), func() {
		s.confirmKillProcess()
	})
	s.killButton.Importance = widget.DangerImportance
	s.killButton.Disable()

	s.treeButton = widget.NewButtonWithIcon("终止进程树", theme.WarningIcon(), func() {
		s.confirmKillTree()
	})
	s.treeButton.Importance = widget.DangerImportance
	s.treeButton.Disable()

	cancelButton := widget.NewButton("取消", s.clear)
	bar := panel(surface, border, container.NewBorder(
		nil,
		nil,
		widget.NewLabel("确认右侧进程路径后，再选择终止占用进程或整个进程树。"),
		container.NewHBox(cancelButton, s.killButton, s.treeButton),
		layout.NewSpacer(),
	))
	return newFixedHeight(56, bar)
}

func (s *uiState) lookup() {
	port, err := portutil.ParsePort(strings.TrimSpace(s.portEntry.Text))
	if err != nil {
		dialog.ShowError(err, s.window)
		return
	}

	s.status.SetText("● 查询中")
	result, err := portutil.Lookup(port)
	if err != nil {
		s.status.SetText("● 查询失败")
		dialog.ShowInformation("查询失败", "请重新输入端口号重试", s.window)
		return
	}
	if !result.Found {
		s.current = nil
		s.setEmpty(fmt.Sprintf("端口 %d 未被占用。", port))
		s.status.SetText("● 未占用")
		return
	}

	s.current = &result
	s.portCell.SetText(fmt.Sprintf("%d", result.Port))
	s.pidCell.SetText(fmt.Sprintf("%d", result.Process.PID))
	s.nameCell.SetText(displayText(result.Process.Name))
	s.parentCell.SetText(parentCellText(result))
	s.stateCell.SetText("占用")

	s.processName.SetText(displayText(result.Process.Name))
	s.commandPath.SetText(displayText(result.Process.Cmdline))
	s.parentName.SetText(parentDisplayText(result))
	s.parentPID.SetText(parentPIDText(result))
	s.hint.SetText("确认右侧完整路径后，再执行终止操作。")
	s.killButton.Enable()
	if result.HasParent {
		s.treeButton.Enable()
	} else {
		s.treeButton.Disable()
	}
	s.status.SetText("● 已找到")
}

func (s *uiState) clear() {
	s.current = nil
	s.portEntry.SetText("")
	s.setEmpty("输入端口并查询后，这里会显示占用该端口的进程。")
	s.status.SetText("● 已就绪")
}

func (s *uiState) setEmpty(message string) {
	s.portCell.SetText("-")
	s.pidCell.SetText("-")
	s.nameCell.SetText("-")
	s.parentCell.SetText("-")
	s.stateCell.SetText("-")
	s.processName.SetText("-")
	s.commandPath.SetText("-")
	s.parentName.SetText("-")
	s.parentPID.SetText("-")
	s.hint.SetText(message)
	s.killButton.Disable()
	s.treeButton.Disable()
}

func (s *uiState) confirmKillProcess() {
	if s.current == nil {
		return
	}
	pid := s.current.Process.PID
	dialog.NewConfirm("终止进程", fmt.Sprintf("确认终止 PID %d？", pid), func(ok bool) {
		if !ok {
			return
		}
		if err := portutil.KillProcess(pid); err != nil {
			dialog.ShowError(err, s.window)
			return
		}
		dialog.ShowInformation("已终止", fmt.Sprintf("PID %d 已终止。", pid), s.window)
		s.lookup()
	}, s.window).Show()
}

func (s *uiState) confirmKillTree() {
	if s.current == nil || !s.current.HasParent {
		return
	}
	pid := s.current.Parent.PID
	dialog.NewConfirm("终止进程树", fmt.Sprintf("确认终止父进程 PID %d 及其子进程？", pid), func(ok bool) {
		if !ok {
			return
		}
		if err := portutil.KillProcessTree(pid); err != nil {
			dialog.ShowError(err, s.window)
			return
		}
		dialog.ShowInformation("已终止", fmt.Sprintf("父进程 PID %d 及其子进程已终止。", pid), s.window)
		s.lookup()
	}, s.window).Show()
}

func panel(fill, stroke color.Color, content fyne.CanvasObject) fyne.CanvasObject {
	rect := coloredRect(fill, stroke)
	return container.NewStack(rect, container.NewPadded(content))
}

func coloredRect(fill, stroke color.Color) *canvas.Rectangle {
	rect := canvas.NewRectangle(fill)
	rect.StrokeColor = stroke
	rect.StrokeWidth = 1
	rect.CornerRadius = 8
	return rect
}

func newPanelTitle(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func newValueLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

func newMonoLabel(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
}

func newFieldLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

func newColumnLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.Alignment = fyne.TextAlignLeading
	return label
}

func newTableCell(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Truncation = fyne.TextTruncateEllipsis
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

func newStatusLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

func displayText(text string) string {
	if strings.TrimSpace(text) == "" {
		return "unknown"
	}
	return strings.TrimSpace(text)
}

func parentCellText(result portutil.LookupResult) string {
	if !result.HasParent {
		return "-"
	}
	return fmt.Sprintf("%d", result.Parent.PID)
}

func parentDisplayText(result portutil.LookupResult) string {
	if !result.HasParent {
		return "-"
	}
	return displayText(result.Parent.Name)
}

func parentPIDText(result portutil.LookupResult) string {
	if !result.HasParent {
		return "-"
	}
	return fmt.Sprintf("PID %d", result.Parent.PID)
}

// fixedSpacer is an invisible widget with a fixed minimum size.
type fixedSpacer struct {
	widget.BaseWidget
	size fyne.Size
}

func newFixedSpacer(w, h float32) *fixedSpacer {
	s := &fixedSpacer{size: fyne.NewSize(w, h)}
	s.ExtendBaseWidget(s)
	return s
}

func (s *fixedSpacer) CreateRenderer() fyne.WidgetRenderer {
	return &fixedSpacerRenderer{size: s.size}
}

type fixedSpacerRenderer struct {
	size fyne.Size
}

func (r *fixedSpacerRenderer) Layout(s fyne.Size)     {}
func (r *fixedSpacerRenderer) MinSize() fyne.Size     { return r.size }
func (r *fixedSpacerRenderer) Objects() []fyne.CanvasObject { return nil }
func (r *fixedSpacerRenderer) Destroy()               {}
func (r *fixedSpacerRenderer) Refresh()               {}
