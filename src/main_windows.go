//go:build windows && (amd64 || arm64)

package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var def = user.NewProc("DefWindowProcW")
var destroy = user.NewProc("DestroyWindow")
var getCursor = user.NewProc("GetCursorPos")
var setPos = user.NewProc("SetWindowPos")
var notify = shell.NewProc("Shell_NotifyIconW")
var monitorRect = user.NewProc("MonitorFromRect")
var monitorInfo = user.NewProc("GetMonitorInfoW")
var dpiForMonitor = syscall.NewLazyDLL("shcore.dll").NewProc("GetDpiForMonitor")
var notice = user.NewProc("MessageBoxW")

func u(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type monitor struct {
	Size         uint32
	Bounds, Work rect
	Flags        uint32
}
type wndClass struct {
	Style                         uint32
	Proc                          uintptr
	ClassExtra, WinExtra          int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
}
type message struct {
	Window  uintptr
	Msg     uint32
	W, L    uintptr
	Time    uint32
	Point   point
	Private uint32
}
type iconData struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, StateMask   uint32
	Info               [256]uint16
	Version            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               [16]byte
	Balloon            uintptr
}

var tray iconData
var hwnd, taskbar uintptr
var cfg Settings
var settingsPath string
var art *Art
var screen surface
var motion Motion
var last Pose
var paused, dragging, force, ready, trayOK, saveWarned bool
var offset point
var nextBlink, blinkEnd, trayRetry time.Time

const trayMsg = 0x8001

func alert(s string) {
	notice.Call(0, uintptr(unsafe.Pointer(u(s))), uintptr(unsafe.Pointer(u("爪爪键盘"))), 0x40030)
}
func persist() {
	if err := save(settingsPath, cfg); err != nil && !saveWarned {
		saveWarned = true
		alert("无法保存桌宠设置。请检查本地应用数据目录的写入权限。")
	}
}
func cursor() point { var p point; getCursor.Call(uintptr(unsafe.Pointer(&p))); return p }
func arrange() error {
	w := cfg.Size
	if art != nil {
		w = art.width
	}
	r := rect{cfg.X, cfg.Y, cfg.X + int32(w), cfg.Y + int32(w*3/4)}
	h, _, _ := monitorRect.Call(uintptr(unsafe.Pointer(&r)), 2)
	mi := monitor{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	ok, _, e := monitorInfo.Call(h, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return e
	}
	var dx, dy uint32
	hr, _, _ := dpiForMonitor.Call(h, 0, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy)))
	if hr != 0 || dx < 48 || dx > 768 {
		dx = 96
	}
	w = (cfg.Size*int(dx) + 48) / 96
	if art == nil || art.width != w {
		art, e = newArt(w, cfg.Pet)
		if e != nil {
			return e
		}
	}
	work := mi.Work
	rw, rh := int32(art.width), int32(art.frame.Bounds().Dy())
	if !cfg.Placed {
		cfg.X = work.R - rw - 16
		cfg.Y = work.B - rh - 12
		cfg.Placed = true
	}
	cfg.X = max(work.L, min(cfg.X, work.R-rw))
	cfg.Y = max(work.T, min(cfg.Y, work.B-rh))
	force = true
	return frame()
}
func frame() error {
	if art == nil {
		return nil
	}
	now := time.Now()
	if !now.Before(nextBlink) {
		blinkEnd = now.Add(130 * time.Millisecond)
		nextBlink = now.Add(time.Duration(3000+rand.Intn(3500)) * time.Millisecond)
	}
	p := motion.pose(now)
	p.Blink = now.Before(blinkEnd)
	if !paused {
		c := cursor()
		p.LookX, p.LookY = gaze(float64(c.X-cfg.X)-float64(art.width)*0.4, float64(c.Y-cfg.Y)-float64(art.width)*0.32, float64(art.width)*0.65)
	}
	if force || p != last {
		if e := screen.paint(art.render(p)); e != nil {
			return e
		}
		last = p
		force = false
	}
	return nil
}
func addTray() bool { ok, _, _ := notify.Call(0, uintptr(unsafe.Pointer(&tray))); return ok != 0 }
func lockStyle() {
	style := uintptr(0x08080088)
	if cfg.Locked {
		style |= 0x20
	}
	user.NewProc("SetWindowLongPtrW").Call(hwnd, ^uintptr(19), style)
	setPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, 0x37)
}
func menu() {
	m, _, _ := user.NewProc("CreatePopupMenu").Call()
	if m == 0 {
		return
	}
	defer user.NewProc("DestroyMenu").Call(m)
	add := func(id int, label string, checked bool) {
		flag := uintptr(0)
		if checked {
			flag = 8
		}
		user.NewProc("AppendMenuW").Call(m, flag, uintptr(id), uintptr(unsafe.Pointer(u(label))))
	}
	sep := func() { user.NewProc("AppendMenuW").Call(m, 0x800, 0, 0) }
	add(1, "奶油花猫", cfg.Pet == "cat")
	add(2, "焦糖垂耳狗", cfg.Pet == "dog")
	sep()
	for i, n := range []int{208, 272, 352} {
		add(i+3, fmt.Sprintf("大小 · %d", n), cfg.Size == n)
	}
	sep()
	lock := "锁定位置（鼠标穿透）"
	if cfg.Locked {
		lock = "解锁位置"
	}
	add(6, lock, cfg.Locked)
	pause := "暂停响应"
	if paused {
		pause = "恢复响应"
	}
	add(7, pause, paused)
	sep()
	add(8, "照片生成说明", false)
	add(9, "退出爪爪键盘", false)
	c := cursor()
	user.NewProc("SetForegroundWindow").Call(hwnd)
	id, _, _ := user.NewProc("TrackPopupMenu").Call(m, 0x182, uintptr(c.X), uintptr(c.Y), 0, hwnd, 0)
	user.NewProc("PostMessageW").Call(hwnd, 0, 0, 0)
	switch id {
	case 1, 2:
		cfg.Pet = []string{"cat", "dog"}[id-1]
		art = nil
	case 3, 4, 5:
		cfg.Size = []int{208, 272, 352}[id-3]
	case 6:
		cfg.Locked = !cfg.Locked
		lockStyle()
	case 7:
		if e := listen(paused); e != nil {
			alert("切换输入监听失败：" + e.Error())
			return
		}
		paused = !paused
		motion = Motion{}
	case 8:
		notice.Call(hwnd, uintptr(unsafe.Pointer(u("当前为第一阶段交互原型，可离线使用两只示例宠物。照片生成功能将在第二阶段接入，需要配置生成服务。"))), uintptr(unsafe.Pointer(u("从照片创建桌宠"))), 0)
		return
	case 9:
		destroy.Call(hwnd)
		return
	default:
		return
	}
	if e := arrange(); e != nil {
		alert(e.Error())
	}
	persist()
}
func windowProc(h, msg, w, l uintptr) uintptr {
	switch msg {
	case 0xff:
		if ready && !paused {
			input(l)
		}
	case 0x113:
		if ready {
			if !trayOK && time.Now().After(trayRetry) {
				trayOK = addTray()
				trayRetry = time.Now().Add(time.Second)
			}
			if e := frame(); e != nil {
				ready = false
				alert("绘制失败：" + e.Error())
				destroy.Call(h)
			}
		}
		return 0
	case 0x201:
		if ready && !cfg.Locked {
			c := cursor()
			offset = point{c.X - cfg.X, c.Y - cfg.Y}
			dragging = true
			user.NewProc("SetCapture").Call(h)
		}
		return 0
	case 0x200:
		if dragging {
			c := cursor()
			cfg.X, cfg.Y = c.X-offset.X, c.Y-offset.Y
			setPos.Call(h, 0, uintptr(cfg.X), uintptr(cfg.Y), 0, 0, 0x15)
		}
		return 0
	case 0x202, 0x215:
		if dragging {
			dragging = false
			user.NewProc("ReleaseCapture").Call()
			arrange()
			persist()
		}
		return 0
	case 0x205:
		if ready {
			menu()
		}
		return 0
	case trayMsg:
		if l == 0x205 || l == 0x202 {
			menu()
		}
		return 0
	case 0x7e, 0x2e0, 0x1a:
		if ready && !dragging {
			arrange()
		}
		return 0
	case 0x11:
		return 1
	case 0x16:
		if w != 0 {
			persist()
		}
		return 0
	case 2:
		if ready && art != nil {
			persist()
		}
		ready = false
		listen(false)
		user.NewProc("KillTimer").Call(h, 1)
		notify.Call(2, uintptr(unsafe.Pointer(&tray)))
		screen.close()
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	if msg == taskbar && taskbar != 0 && ready {
		trayOK = addTray()
		return 0
	}
	v, _, _ := def.Call(h, msg, w, l)
	return v
}
func run() error {
	runtime.LockOSThread()
	// Single instance avoids duplicate hooks, trays and competing settings writes.
	mutex, _, e := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(u("Local\\PawKeyboard.Stage1"))))
	if mutex == 0 {
		return e
	}
	defer kernel.NewProc("CloseHandle").Call(mutex)
	if e == syscall.Errno(183) {
		return nil
	}
	dpi := user.NewProc("SetProcessDpiAwarenessContext")
	var ok uintptr
	if dpi.Find() == nil {
		ok, _, _ = dpi.Call(^uintptr(3))
	}
	if ok == 0 {
		syscall.NewLazyDLL("shcore.dll").NewProc("SetProcessDpiAwareness").Call(2)
	}
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		dir, e = os.UserConfigDir()
		if e != nil {
			return e
		}
	}
	settingsPath = filepath.Join(dir, "PawKeyboard", "settings.json")
	cfg = load(settingsPath)
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := u("PawKeyboardSticker")
	arrow, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	wc := wndClass{Proc: syscall.NewCallback(windowProc), Instance: instance, Name: name, Cursor: arrow}
	ok, _, e = user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
	if ok == 0 {
		return e
	}
	hwnd, _, e = user.NewProc("CreateWindowExW").Call(0x08080088, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(u("爪爪键盘"))), 0x80000000, 0, 0, 1, 1, 0, 0, instance, 0)
	if hwnd == 0 {
		return e
	}
	defer func() {
		if ready {
			destroy.Call(hwnd)
		}
	}()
	iconBytes, e := files.ReadFile("assets/tray.png")
	if e != nil {
		return e
	}
	icon, _, _ := user.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&iconBytes[0])), uintptr(len(iconBytes)), 1, 0x30000, 0, 0, 0)
	if icon != 0 {
		defer user.NewProc("DestroyIcon").Call(icon)
	} else {
		icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	}
	tray = iconData{Window: hwnd, ID: 1, Flags: 7, Message: trayMsg, Icon: icon}
	tray.Size = uint32(unsafe.Sizeof(tray))
	tip, _ := syscall.UTF16FromString("爪爪键盘 · 点击管理桌宠")
	copy(tray.Tip[:], tip)
	taskbar, _, _ = user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(u("TaskbarCreated"))))
	trayOK = addTray()
	if !trayOK {
		return fmt.Errorf("无法添加系统托盘图标，请在桌面加载后重新启动")
	}
	ready = true
	lockStyle()
	if e = listen(true); e != nil {
		return fmt.Errorf("启动输入监听失败：%w", e)
	}
	nextBlink = time.Now().Add(3 * time.Second)
	if e = arrange(); e != nil {
		return e
	}
	user.NewProc("ShowWindow").Call(hwnd, 4)
	timer, _, e := user.NewProc("SetTimer").Call(hwnd, 1, 16, 0)
	if timer == 0 {
		return e
	}
	var msg message
	get := user.NewProc("GetMessageW")
	dispatch := user.NewProc("DispatchMessageW")
	for {
		ret, _, err := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) == -1 {
			return err
		}
		if ret == 0 {
			break
		}
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		alert("爪爪键盘启动或运行失败：" + e.Error())
	}
}
