//go:build linux

package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	ioctlTCGETS     = 0x5401
	ioctlTCSETS     = 0x5402
	ioctlTIOCGWINSZ = 0x5413
)

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func getTermSize(fd uintptr) (cols, rows int) {
	var ws winsize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, ioctlTIOCGWINSZ, uintptr(unsafe.Pointer(&ws)))
	if errno == 0 && ws.Col > 0 && ws.Row > 0 {
		return int(ws.Col), int(ws.Row)
	}
	return 80, 24
}

func setRawMode(fd uintptr) (restore func(), ok bool) {
	var oldState syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, ioctlTCGETS, uintptr(unsafe.Pointer(&oldState)))
	if errno != 0 {
		return func() {}, false
	}
	raw := oldState
	raw.Lflag &^= syscall.ECHO | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Iflag &^= syscall.IXON | syscall.ICRNL
	raw.Cc[syscall.VMIN] = 0
	raw.Cc[syscall.VTIME] = 0
	_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, ioctlTCSETS, uintptr(unsafe.Pointer(&raw)))
	if errno != 0 {
		return func() {}, false
	}
	return func() {
		syscall.Syscall(syscall.SYS_IOCTL, fd, ioctlTCSETS, uintptr(unsafe.Pointer(&oldState)))
	}, true
}

func main() {
	cfg := DefaultConfig()
	effectFlag := flag.String("effect", cfg.Effect, "effect name or 'random'")
	themeFlag := flag.String("theme", cfg.Theme, "theme id (hackerman, classic, oled-hackerman, amber, monochrome)")
	speedFlag := flag.Float64("speed", cfg.Speed, "animation speed multiplier (e.g. 0.65, 1.0, 1.45)")
	labelFlag := flag.Bool("label", cfg.ShowLabel, "show subtle effect name in bottom-right corner")
	inputFlag := flag.String("input", "", "optional custom ASCII art text file")
	listEffects := flag.Bool("list-effects", false, "list available animation effects and exit")
	listThemes := flag.Bool("list-themes", false, "list available color themes and exit")
	printArt := flag.Bool("print-art", false, "print the embedded Hemati screensaver.txt and exit")
	fpsFlag := flag.Int("fps", 45, "target frame rate (15-60)")
	flag.Parse()

	if *printArt {
		fmt.Print(embeddedArt)
		return
	}
	if *listEffects {
		fmt.Println("random")
		for _, name := range AllEffectNames {
			fmt.Println(name)
		}
		return
	}
	if *listThemes {
		for _, th := range Themes {
			fmt.Printf("%-16s %s\n", th.ID, th.Name)
		}
		return
	}

	cfg.Effect = *effectFlag
	cfg.Theme = *themeFlag
	cfg.Speed = *speedFlag
	cfg.ShowLabel = *labelFlag

	art := LoadArt()
	if *inputFlag != "" {
		b, err := os.ReadFile(*inputFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading %s: %v\n", *inputFlag, err)
			os.Exit(1)
		}
		art = ParseArt(string(b))
	}

	fps := *fpsFlag
	if fps < 15 {
		fps = 15
	}
	if fps > 60 {
		fps = 60
	}

	outFd := os.Stdout.Fd()
	inFd := os.Stdin.Fd()
	cols, rows := getTermSize(outFd)

	restoreTerm, isTTY := setRawMode(inFd)
	defer restoreTerm()

	// Enter alternate screen, hide cursor, clear screen.
	w := bufio.NewWriterSize(os.Stdout, 64*1024)
	fmt.Fprint(w, "\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H")
	w.Flush()
	defer func() {
		fmt.Fprint(os.Stdout, "\x1b[0m\x1b[?25h\x1b[?1049l")
	}()

	// Construct engine sized directly to terminal cells (1x1 cell units).
	eng := newTerminalEngine(art, cfg, cols, rows)

	sigCh := make(chan os.Signal, 4)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH)
	defer signal.Stop(sigCh)

	keyCh := make(chan byte, 4)
	if isTTY {
		go func() {
			var b [1]byte
			for {
				n, err := os.Stdin.Read(b[:])
				if err != nil {
					return
				}
				if n == 1 {
					keyCh <- b[0]
				} else {
					time.Sleep(15 * time.Millisecond)
				}
			}
		}()
	}

	ticker := time.NewTicker(time.Second / time.Duration(fps))
	defer ticker.Stop()
	last := time.Now()
	var sb strings.Builder

	for {
		select {
		case sig := <-sigCh:
			if sig == syscall.SIGWINCH {
				cols, rows = getTermSize(outFd)
				resizeTerminalEngine(eng, cols, rows)
				fmt.Fprint(w, "\x1b[2J")
				continue
			}
			return
		case key := <-keyCh:
			if key == ' ' {
				eng.StartNextEffect()
				continue
			}
			return
		case now := <-ticker.C:
			dt := now.Sub(last).Seconds()
			last = now
			eng.Update(dt)
			renderANSI(&sb, eng.Buffer, eng.Theme.Background)
			w.WriteString(sb.String())
			w.Flush()
		}
	}
}

func newTerminalEngine(art Art, cfg Config, cols, rows int) *Engine {
	eng := NewEngine(art, cfg, cols, rows*2, time.Now().UnixNano())
	resizeTerminalEngine(eng, cols, rows)
	return eng
}

func resizeTerminalEngine(eng *Engine, cols, rows int) {
	if cols < 10 {
		cols = 10
	}
	if rows < 6 {
		rows = 6
	}
	eng.Layout = GridLayout{
		Cols:  cols,
		Rows:  rows,
		CellW: 1,
		CellH: 1,
	}
	eng.Buffer = NewCellBuffer(cols, rows)
	eng.artStartX = (cols - eng.Art.Width) / 2
	eng.artStartY = (rows - eng.Art.Height) / 2
	if eng.artStartX < 0 {
		eng.artStartX = 0
	}
	if eng.artStartY < 0 {
		eng.artStartY = 0
	}
	eng.reinitCurrent()
}

func renderANSI(sb *strings.Builder, buf *CellBuffer, bg Color) {
	sb.Reset()
	// Move home and set terminal background color.
	fmt.Fprintf(sb, "\x1b[H\x1b[48;2;%d;%d;%dm", bg.R, bg.G, bg.B)

	var lastFG Color
	hasFG := false
	for r := 0; r < buf.Rows; r++ {
		if r > 0 {
			sb.WriteString("\r\n")
		}
		rowOff := r * buf.Cols
		for c := 0; c < buf.Cols; c++ {
			cell := buf.Cells[rowOff+c]
			if !cell.Set {
				sb.WriteByte(' ')
				continue
			}
			if !hasFG || cell.FG != lastFG {
				fmt.Fprintf(sb, "\x1b[38;2;%d;%d;%dm", cell.FG.R, cell.FG.G, cell.FG.B)
				lastFG = cell.FG
				hasFG = true
			}
			sb.WriteRune(cell.Char)
		}
	}
	sb.WriteString("\x1b[0m")
}
