//go:build windows

package main

import (
	"math"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	procGetModuleHandleW            = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW                = kernel32.NewProc("CreateMutexW")
	procCloseHandle                 = kernel32.NewProc("CloseHandle")
	procSetProcessDpiAwarenessCtx   = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware          = user32.NewProc("SetProcessDPIAware")
	procRegisterClassExW            = user32.NewProc("RegisterClassExW")
	procCreateWindowExW             = user32.NewProc("CreateWindowExW")
	procDefWindowProcW              = user32.NewProc("DefWindowProcW")
	procShowWindow                  = user32.NewProc("ShowWindow")
	procSetWindowPos                = user32.NewProc("SetWindowPos")
	procUpdateWindow                = user32.NewProc("UpdateWindow")
	procDestroyWindow               = user32.NewProc("DestroyWindow")
	procGetMessageW                 = user32.NewProc("GetMessageW")
	procTranslateMessage            = user32.NewProc("TranslateMessage")
	procDispatchMessageW            = user32.NewProc("DispatchMessageW")
	procPostQuitMessage             = user32.NewProc("PostQuitMessage")
	procSetTimer                    = user32.NewProc("SetTimer")
	procKillTimer                   = user32.NewProc("KillTimer")
	procInvalidateRect              = user32.NewProc("InvalidateRect")
	procBeginPaint                  = user32.NewProc("BeginPaint")
	procEndPaint                    = user32.NewProc("EndPaint")
	procGetClientRect               = user32.NewProc("GetClientRect")
	procGetWindowRect               = user32.NewProc("GetWindowRect")
	procGetCursorPos                = user32.NewProc("GetCursorPos")
	procShowCursor                  = user32.NewProc("ShowCursor")
	procSetCursor                   = user32.NewProc("SetCursor")
	procLoadCursorW                 = user32.NewProc("LoadCursorW")
	procGetDpiForWindow             = user32.NewProc("GetDpiForWindow")
	procEnumDisplayMonitors         = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW             = user32.NewProc("GetMonitorInfoW")
	procGetSystemMetrics            = user32.NewProc("GetSystemMetrics")
	procIsWindow                    = user32.NewProc("IsWindow")
	procSendMessageW                = user32.NewProc("SendMessageW")
	procEnableWindow                = user32.NewProc("EnableWindow")
	procSetForegroundWindow         = user32.NewProc("SetForegroundWindow")
	procSetFocus                    = user32.NewProc("SetFocus")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procGdiFlush           = gdi32.NewProc("GdiFlush")
	procCreateFontW        = gdi32.NewProc("CreateFontW")
	procSetBkMode          = gdi32.NewProc("SetBkMode")
	procSetTextColor       = gdi32.NewProc("SetTextColor")
	procExtTextOutW        = gdi32.NewProc("ExtTextOutW")
	procGetStockObject     = gdi32.NewProc("GetStockObject")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsPopup            = 0x80000000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x00010000
	wsBorder           = 0x00800000
	wsCaption          = 0x00C00000
	wsSysMenu          = 0x00080000
	wsVScroll          = 0x00200000
	wsExTopmost        = 0x00000008
	wsExToolWindow     = 0x00000080

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	swShow = 5

	wmDestroy     = 0x0002
	wmSize        = 0x0005
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmSetCursor   = 0x0020
	wmSetFont     = 0x0030
	wmKeyDown     = 0x0100
	wmSysKeyDown  = 0x0104
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmRButtonDown = 0x0204
	wmMButtonDown = 0x0207

	bsPushButton    = 0x00000000
	bsDefPushButton = 0x00000001
	bsAutoCheckBox  = 0x00000003
	bmGetCheck      = 0x00F0
	bmSetCheck      = 0x00F1
	bstChecked      = 1

	cbsDropDownList = 0x0003
	cbAddString     = 0x0143
	cbSetCurSel     = 0x014E
	cbGetCurSel     = 0x0147

	idcArrow      = 32512
	srcCopy       = 0x00CC0020
	dibRGBColors  = 0
	biRGB         = 0
	transparentBk = 1
	cleartypeQual = 5
	fixedPitch    = 1
	ffModern      = 48
	colorBtnFace  = 15

	smCXScreen = 0
	smCYScreen = 1

	timerID = 1
)

type point struct {
	X, Y int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

func enableDPIAwareness() {
	if procSetProcessDpiAwarenessCtx.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
		const perMonitorAwareV2 = ^uintptr(3)
		procSetProcessDpiAwarenessCtx.Call(perMonitorAwareV2)
		return
	}
	if procSetProcessDPIAware.Find() == nil {
		procSetProcessDPIAware.Call()
	}
}

func rgbRef(c Color) uintptr {
	return uintptr(uint32(c.R) | (uint32(c.G) << 8) | (uint32(c.B) << 16))
}

type surface struct {
	hwnd         uintptr
	memDC        uintptr
	dib          uintptr
	oldBmp       uintptr
	font         uintptr
	oldFont      uintptr
	fontCellH    int
	width        int
	height       int
	pixels       []byte
	engine       *Engine
	deferredText []TextCell
	lastTick     time.Time
}

func (s *surface) resize(w, h int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if s.width == w && s.height == h && s.dib != 0 {
		return
	}
	s.destroyGDI()
	s.width = w
	s.height = h

	s.memDC, _, _ = procCreateCompatibleDC.Call(0)
	bmi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:       int32(w),
			BiHeight:      -int32(h), // negative = top-down DIB
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: biRGB,
		},
	}
	var bits unsafe.Pointer
	s.dib, _, _ = procCreateDIBSection.Call(
		s.memDC,
		uintptr(unsafe.Pointer(&bmi)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if s.dib != 0 && bits != nil {
		s.oldBmp, _, _ = procSelectObject.Call(s.memDC, s.dib)
		s.pixels = unsafe.Slice((*byte)(bits), w*h*4)
	}
	if s.engine != nil {
		s.engine.Resize(w, h)
		s.ensureFont(s.engine.Layout.CellH)
	}
}

func (s *surface) ensureFont(cellH int) {
	if cellH < 10 || s.memDC == 0 {
		return
	}
	if s.font != 0 && s.fontCellH == cellH {
		return
	}
	if s.font != 0 {
		procSelectObject.Call(s.memDC, s.oldFont)
		procDeleteObject.Call(s.font)
		s.font = 0
	}
	face, _ := syscall.UTF16PtrFromString("Cascadia Mono")
	// Height negative means character height in pixels.
	h := -int32(math.Round(float64(cellH) * 0.86))
	s.font, _, _ = procCreateFontW.Call(
		uintptr(h),
		0, 0, 0,
		400, // FW_NORMAL
		0, 0, 0,
		1, // DEFAULT_CHARSET
		0, 0,
		cleartypeQual,
		fixedPitch|ffModern,
		uintptr(unsafe.Pointer(face)),
	)
	if s.font != 0 {
		s.oldFont, _, _ = procSelectObject.Call(s.memDC, s.font)
		s.fontCellH = cellH
	}
}

func (s *surface) destroyGDI() {
	if s.memDC != 0 {
		if s.font != 0 {
			procSelectObject.Call(s.memDC, s.oldFont)
			procDeleteObject.Call(s.font)
			s.font = 0
		}
		if s.dib != 0 {
			procSelectObject.Call(s.memDC, s.oldBmp)
			procDeleteObject.Call(s.dib)
			s.dib = 0
		}
		procDeleteDC.Call(s.memDC)
		s.memDC = 0
	}
	s.pixels = nil
}

func (s *surface) stepAndDraw() {
	if s.engine == nil || len(s.pixels) == 0 || s.memDC == 0 {
		return
	}
	now := time.Now()
	dt := now.Sub(s.lastTick).Seconds()
	s.lastTick = now
	if dt <= 0 || dt > 0.1 {
		dt = 1.0 / 60.0
	}

	s.engine.Update(dt)
	s.ensureFont(s.engine.Layout.CellH)

	useGDI := s.font != 0 && s.engine.Layout.CellW >= 7
	RenderBufferToPixels(
		s.engine.Buffer,
		s.engine.Layout,
		s.engine.Theme.Background,
		s.pixels,
		s.width,
		s.height,
		true, // BGRA for Win32 DIBSection
		useGDI,
		&s.deferredText,
	)

	procGdiFlush.Call()
	if useGDI && len(s.deferredText) > 0 {
		procSetBkMode.Call(s.memDC, transparentBk)
		for _, tc := range s.deferredText {
			procSetTextColor.Call(s.memDC, rgbRef(tc.Color))
			u := uint16(tc.Char)
			x := tc.X + tc.W/8
			y := tc.Y + tc.H/12
			procExtTextOutW.Call(
				s.memDC,
				uintptr(x),
				uintptr(y),
				0,
				0,
				uintptr(unsafe.Pointer(&u)),
				1,
				0,
			)
		}
	}
}

func (s *surface) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc != 0 && s.memDC != 0 && s.dib != 0 {
		procBitBlt.Call(hdc, 0, 0, uintptr(s.width), uintptr(s.height), s.memDC, 0, 0, srcCopy)
	}
	procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

// ============================================================================
// Screensaver Runner (/s fullscreen, /p preview, /w windowed test)
// ============================================================================

type saverMode int

const (
	modeFullscreen saverMode = iota
	modePreview
	modeWindowed
)

type saverApp struct {
	mode       saverMode
	parentHwnd uintptr
	art        Art
	cfg        Config
	surfaces   map[uintptr]*surface
	startTime  time.Time
	initCursor point
	hasCursor  bool
	quitting   bool
}

var activeSaver *saverApp
var saverClassRegistered bool

func runScreensaver(mode saverMode, parentHwnd uintptr, cfg Config) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	enableDPIAwareness()

	if mode == modeFullscreen {
		// Prevent duplicate fullscreen instances.
		mName, _ := syscall.UTF16PtrFromString("Global\\HematiScreensaverInstance")
		hMutex, _, lastErr := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(mName)))
		if hMutex != 0 {
			defer procCloseHandle.Call(hMutex)
			if lastErr == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
				return
			}
		}
	}

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("HematiScreensaverWndClass")

	if !saverClassRegistered {
		cursor := uintptr(0)
		if mode != modeFullscreen {
			cursor, _, _ = procLoadCursorW.Call(0, idcArrow)
		}
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			Style:         csHRedraw | csVRedraw,
			LpfnWndProc:   syscall.NewCallback(saverWndProc),
			HInstance:     hInst,
			HCursor:       cursor,
			LpszClassName: className,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		saverClassRegistered = true
	}

	app := &saverApp{
		mode:       mode,
		parentHwnd: parentHwnd,
		art:        LoadArt(),
		cfg:        cfg,
		surfaces:   make(map[uintptr]*surface),
		startTime:  time.Now(),
	}
	if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&app.initCursor))); r != 0 {
		app.hasCursor = true
	}
	activeSaver = app
	defer func() {
		for _, s := range app.surfaces {
			s.destroyGDI()
		}
		activeSaver = nil
	}()

	title, _ := syscall.UTF16PtrFromString("Hemati Screensaver")
	baseSeed := time.Now().UnixNano()

	switch mode {
	case modeFullscreen:
		monitors := enumerateMonitors()
		if len(monitors) == 0 {
			w, _, _ := procGetSystemMetrics.Call(smCXScreen)
			h, _, _ := procGetSystemMetrics.Call(smCYScreen)
			monitors = []rect{{0, 0, int32(w), int32(h)}}
		}
		procShowCursor.Call(0) // Hide mouse cursor.
		defer procShowCursor.Call(1)

		for idx, m := range monitors {
			w := int(m.Right - m.Left)
			h := int(m.Bottom - m.Top)
			hwnd, _, _ := procCreateWindowExW.Call(
				wsExTopmost|wsExToolWindow,
				uintptr(unsafe.Pointer(className)),
				uintptr(unsafe.Pointer(title)),
				wsPopup|wsVisible,
				uintptr(m.Left), uintptr(m.Top),
				uintptr(w), uintptr(h),
				0, 0, hInst, 0,
			)
			if hwnd == 0 {
				continue
			}
			app.attachSurface(hwnd, w, h, baseSeed+int64(idx)*7919)
			procShowWindow.Call(hwnd, swShow)
			procUpdateWindow.Call(hwnd)
			if idx == 0 {
				procSetForegroundWindow.Call(hwnd)
				procSetFocus.Call(hwnd)
			}
		}

	case modePreview:
		if parentHwnd == 0 {
			return
		}
		var rc rect
		procGetClientRect.Call(parentHwnd, uintptr(unsafe.Pointer(&rc)))
		w := int(rc.Right - rc.Left)
		h := int(rc.Bottom - rc.Top)
		if w < 16 {
			w = 152
		}
		if h < 16 {
			h = 112
		}
		hwnd, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(className)),
			uintptr(unsafe.Pointer(title)),
			wsChild|wsVisible,
			0, 0, uintptr(w), uintptr(h),
			parentHwnd, 0, hInst, 0,
		)
		if hwnd == 0 {
			return
		}
		app.attachSurface(hwnd, w, h, baseSeed)
		procShowWindow.Call(hwnd, swShow)
		procUpdateWindow.Call(hwnd)

	case modeWindowed:
		w, h := 1280, 720
		sw, _, _ := procGetSystemMetrics.Call(smCXScreen)
		sh, _, _ := procGetSystemMetrics.Call(smCYScreen)
		x := (int(sw) - w) / 2
		y := (int(sh) - h) / 2
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		hwnd, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(className)),
			uintptr(unsafe.Pointer(title)),
			wsOverlappedWindow|wsVisible,
			uintptr(x), uintptr(y), uintptr(w), uintptr(h),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			return
		}
		var rc rect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		app.attachSurface(hwnd, int(rc.Right-rc.Left), int(rc.Bottom-rc.Top), baseSeed)
		procShowWindow.Call(hwnd, swShow)
		procUpdateWindow.Call(hwnd)
	}

	if len(app.surfaces) == 0 {
		return
	}

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (a *saverApp) attachSurface(hwnd uintptr, w, h int, seed int64) {
	eng := NewEngine(a.art, a.cfg, w, h, seed)
	s := &surface{
		hwnd:     hwnd,
		engine:   eng,
		lastTick: time.Now(),
	}
	s.resize(w, h)
	s.stepAndDraw()
	a.surfaces[hwnd] = s
	procSetTimer.Call(hwnd, timerID, 16, 0) // ~60 FPS
}

func (a *saverApp) quitAll() {
	if a.quitting {
		return
	}
	a.quitting = true
	for hwnd, s := range a.surfaces {
		procKillTimer.Call(hwnd, timerID)
		s.destroyGDI()
		procDestroyWindow.Call(hwnd)
	}
	procPostQuitMessage.Call(0)
}

func saverWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	app := activeSaver
	if app == nil {
		ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return ret
	}

	switch msg {
	case wmEraseBkgnd:
		return 1 // Handled in WM_PAINT via double-buffered BitBlt.

	case wmSetCursor:
		if app.mode == modeFullscreen {
			procSetCursor.Call(0)
			return 1
		}

	case wmSize:
		if s, ok := app.surfaces[hwnd]; ok {
			w := int(lParam & 0xFFFF)
			h := int((lParam >> 16) & 0xFFFF)
			if w > 0 && h > 0 {
				s.resize(w, h)
			}
		}
		return 0

	case wmTimer:
		if app.mode == modePreview && app.parentHwnd != 0 {
			alive, _, _ := procIsWindow.Call(app.parentHwnd)
			if alive == 0 {
				app.quitAll()
				return 0
			}
		}
		if s, ok := app.surfaces[hwnd]; ok {
			s.stepAndDraw()
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case wmPaint:
		if s, ok := app.surfaces[hwnd]; ok {
			s.paint(hwnd)
			return 0
		}

	case wmKeyDown, wmSysKeyDown:
		if app.mode == modeFullscreen {
			app.quitAll()
			return 0
		}
		if app.mode == modeWindowed && wParam == 0x1B { // VK_ESCAPE
			app.quitAll()
			return 0
		}
		if app.mode == modeWindowed && wParam == 0x20 { // VK_SPACE -> next effect!
			if s, ok := app.surfaces[hwnd]; ok && s.engine != nil {
				s.engine.StartNextEffect()
			}
			return 0
		}

	case wmLButtonDown, wmRButtonDown, wmMButtonDown:
		if app.mode == modeFullscreen {
			app.quitAll()
			return 0
		}

	case wmMouseMove:
		if app.mode == modeFullscreen && time.Since(app.startTime) > 450*time.Millisecond {
			var pt point
			if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); r != 0 {
				if !app.hasCursor {
					app.initCursor = pt
					app.hasCursor = true
				} else {
					dx := absInt(int(pt.X - app.initCursor.X))
					dy := absInt(int(pt.Y - app.initCursor.Y))
					if dx > 8 || dy > 8 {
						app.quitAll()
						return 0
					}
				}
			}
		}

	case wmClose, wmDestroy:
		app.quitAll()
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

var monitorResults []rect

func monitorEnumCallback(hMonitor, hdcMonitor uintptr, lprcMonitor *rect, dwData uintptr) uintptr {
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&mi))); r != 0 {
		monitorResults = append(monitorResults, mi.RcMonitor)
	} else if lprcMonitor != nil {
		monitorResults = append(monitorResults, *lprcMonitor)
	}
	return 1
}

func enumerateMonitors() []rect {
	monitorResults = nil
	cb := syscall.NewCallback(monitorEnumCallback)
	procEnumDisplayMonitors.Call(0, 0, cb, 0)
	return monitorResults
}

// ============================================================================
// Native Win32 Configuration Dialog (/c)
// ============================================================================

const (
	idComboEffect = 101
	idComboTheme  = 102
	idComboSpeed  = 103
	idCheckLabel  = 104
	idBtnPreview  = 105
	idBtnOK       = 1
	idBtnCancel   = 2
)

type settingsDialog struct {
	hwnd        uintptr
	parentHwnd  uintptr
	font        uintptr
	dpiScale    float64
	comboEffect uintptr
	comboTheme  uintptr
	comboSpeed  uintptr
	checkLabel  uintptr
	effectKeys  []string
	speedValues []float64
	cfg         Config
}

func (d *settingsDialog) sc(v int) int {
	return int(math.Round(float64(v) * d.dpiScale))
}

var activeSettings *settingsDialog
var settingsClassRegistered bool

func runConfigDialog(parentHwnd uintptr) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	enableDPIAwareness()
	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("HematiSettingsWndClass")

	if !settingsClassRegistered {
		cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			Style:         csHRedraw | csVRedraw,
			LpfnWndProc:   syscall.NewCallback(settingsWndProc),
			HInstance:     hInst,
			HCursor:       cursor,
			HbrBackground: uintptr(colorBtnFace + 1),
			LpszClassName: className,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		settingsClassRegistered = true
	}

	dlg := &settingsDialog{
		parentHwnd:  parentHwnd,
		dpiScale:    1.0,
		cfg:         LoadConfig(),
		effectKeys:  append([]string{"random"}, AllEffectNames...),
		speedValues: []float64{0.65, 1.0, 1.45},
	}
	if parentHwnd != 0 && procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(parentHwnd); dpi >= 96 {
			dlg.dpiScale = float64(dpi) / 96.0
		}
	}
	activeSettings = dlg
	defer func() {
		if dlg.font != 0 {
			procDeleteObject.Call(dlg.font)
		}
		if parentHwnd != 0 {
			procEnableWindow.Call(parentHwnd, 1)
			procSetForegroundWindow.Call(parentHwnd)
		}
		activeSettings = nil
	}()

	winW, winH := dlg.sc(430), dlg.sc(315)
	sw, _, _ := procGetSystemMetrics.Call(smCXScreen)
	sh, _, _ := procGetSystemMetrics.Call(smCYScreen)
	x := (int(sw) - winW) / 2
	y := (int(sh) - winH) / 2
	if parentHwnd != 0 {
		var pr rect
		if r, _, _ := procGetWindowRect.Call(parentHwnd, uintptr(unsafe.Pointer(&pr))); r != 0 {
			x = int(pr.Left) + (int(pr.Right-pr.Left)-winW)/2
			y = int(pr.Top) + (int(pr.Bottom-pr.Top)-winH)/2
		}
		procEnableWindow.Call(parentHwnd, 0)
	}

	title, _ := syscall.UTF16PtrFromString("Hemati Screensaver Settings")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsCaption|wsSysMenu|wsVisible,
		uintptr(x), uintptr(y), uintptr(winW), uintptr(winH),
		parentHwnd, 0, hInst, 0,
	)
	if hwnd == 0 {
		return
	}
	dlg.hwnd = hwnd
	if dlg.dpiScale == 1.0 && procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(hwnd); dpi > 96 {
			dlg.dpiScale = float64(dpi) / 96.0
			newW, newH := dlg.sc(430), dlg.sc(315)
			newX := (int(sw) - newW) / 2
			newY := (int(sh) - newH) / 2
			procSetWindowPos.Call(hwnd, 0, uintptr(newX), uintptr(newY), uintptr(newW), uintptr(newH), 0x0004) // SWP_NOZORDER
		}
	}

	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	fontH := -int32(dlg.sc(15))
	dlg.font, _, _ = procCreateFontW.Call(
		uintptr(fontH),
		0, 0, 0, 400, 0, 0, 0, 1, 0, 0, cleartypeQual, 0,
		uintptr(unsafe.Pointer(face)),
	)

	dlg.buildControls(hInst)
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (d *settingsDialog) addControl(hInst uintptr, cls, text string, style uint32, x, y, w, h, id int) uintptr {
	clsPtr, _ := syscall.UTF16PtrFromString(cls)
	txtPtr, _ := syscall.UTF16PtrFromString(text)
	hCtrl, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsPtr)),
		uintptr(unsafe.Pointer(txtPtr)),
		uintptr(wsChild|wsVisible|style),
		uintptr(d.sc(x)), uintptr(d.sc(y)), uintptr(d.sc(w)), uintptr(d.sc(h)),
		d.hwnd, uintptr(id), hInst, 0,
	)
	if hCtrl != 0 && d.font != 0 {
		procSendMessageW.Call(hCtrl, wmSetFont, d.font, 1)
	}
	return hCtrl
}

func (d *settingsDialog) buildControls(hInst uintptr) {
	// Effect selector
	d.addControl(hInst, "STATIC", "Animation Effect:", 0, 20, 22, 130, 22, 0)
	d.comboEffect = d.addControl(hInst, "COMBOBOX", "", wsTabStop|wsVScroll|cbsDropDownList, 155, 18, 240, 260, idComboEffect)
	selEffect := 0
	for i, key := range d.effectKeys {
		label := EffectDisplayNames[key]
		if label == "" {
			label = key
		}
		ptr, _ := syscall.UTF16PtrFromString(label)
		procSendMessageW.Call(d.comboEffect, cbAddString, 0, uintptr(unsafe.Pointer(ptr)))
		if key == d.cfg.Effect {
			selEffect = i
		}
	}
	procSendMessageW.Call(d.comboEffect, cbSetCurSel, uintptr(selEffect), 0)

	// Theme selector
	d.addControl(hInst, "STATIC", "Color Theme:", 0, 20, 62, 130, 22, 0)
	d.comboTheme = d.addControl(hInst, "COMBOBOX", "", wsTabStop|wsVScroll|cbsDropDownList, 155, 58, 240, 200, idComboTheme)
	selTheme := 0
	for i, th := range Themes {
		ptr, _ := syscall.UTF16PtrFromString(th.Name)
		procSendMessageW.Call(d.comboTheme, cbAddString, 0, uintptr(unsafe.Pointer(ptr)))
		if th.ID == d.cfg.Theme {
			selTheme = i
		}
	}
	procSendMessageW.Call(d.comboTheme, cbSetCurSel, uintptr(selTheme), 0)

	// Speed selector
	d.addControl(hInst, "STATIC", "Animation Speed:", 0, 20, 102, 130, 22, 0)
	d.comboSpeed = d.addControl(hInst, "COMBOBOX", "", wsTabStop|wsVScroll|cbsDropDownList, 155, 98, 240, 140, idComboSpeed)
	speedLabels := []string{"Slow (Relaxed)", "Normal (Omarchy Default)", "Fast (Energetic)"}
	selSpeed := 1
	for i, lbl := range speedLabels {
		ptr, _ := syscall.UTF16PtrFromString(lbl)
		procSendMessageW.Call(d.comboSpeed, cbAddString, 0, uintptr(unsafe.Pointer(ptr)))
		if math.Abs(d.cfg.Speed-d.speedValues[i]) < 0.15 {
			selSpeed = i
		}
	}
	procSendMessageW.Call(d.comboSpeed, cbSetCurSel, uintptr(selSpeed), 0)

	// Show label checkbox
	d.checkLabel = d.addControl(hInst, "BUTTON", "Show subtle effect name in bottom-right corner", wsTabStop|bsAutoCheckBox, 20, 142, 375, 24, idCheckLabel)
	if d.cfg.ShowLabel {
		procSendMessageW.Call(d.checkLabel, bmSetCheck, bstChecked, 0)
	}

	// Tip note
	d.addControl(hInst, "STATIC", "Tip: Place a custom screensaver.txt beside Hemati.scr to customize the ASCII wordmark.", 0, 20, 178, 375, 36, 0)

	// Buttons
	d.addControl(hInst, "BUTTON", "Preview", wsTabStop|bsPushButton, 20, 232, 95, 30, idBtnPreview)
	d.addControl(hInst, "BUTTON", "OK", wsTabStop|bsDefPushButton, 210, 232, 88, 30, idBtnOK)
	d.addControl(hInst, "BUTTON", "Cancel", wsTabStop|bsPushButton, 307, 232, 88, 30, idBtnCancel)
}

func (d *settingsDialog) readControls() Config {
	cfg := DefaultConfig()
	if idx, _, _ := procSendMessageW.Call(d.comboEffect, cbGetCurSel, 0, 0); int(idx) >= 0 && int(idx) < len(d.effectKeys) {
		cfg.Effect = d.effectKeys[idx]
	}
	if idx, _, _ := procSendMessageW.Call(d.comboTheme, cbGetCurSel, 0, 0); int(idx) >= 0 && int(idx) < len(Themes) {
		cfg.Theme = Themes[idx].ID
	}
	if idx, _, _ := procSendMessageW.Call(d.comboSpeed, cbGetCurSel, 0, 0); int(idx) >= 0 && int(idx) < len(d.speedValues) {
		cfg.Speed = d.speedValues[idx]
	}
	chk, _, _ := procSendMessageW.Call(d.checkLabel, bmGetCheck, 0, 0)
	cfg.ShowLabel = (chk == bstChecked)
	return cfg
}

func settingsWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	dlg := activeSettings
	if dlg == nil {
		ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return ret
	}

	switch msg {
	case wmCommand:
		id := int(wParam & 0xFFFF)
		switch id {
		case idBtnOK:
			_ = SaveConfig(dlg.readControls())
			procDestroyWindow.Call(hwnd)
			return 0
		case idBtnCancel:
			procDestroyWindow.Call(hwnd)
			return 0
		case idBtnPreview:
			cfg := dlg.readControls()
			procShowWindow.Call(hwnd, 0) // SW_HIDE during preview
			runScreensaver(modeFullscreen, 0, cfg)
			procShowWindow.Call(hwnd, swShow)
			procSetForegroundWindow.Call(hwnd)
			return 0
		}
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}
