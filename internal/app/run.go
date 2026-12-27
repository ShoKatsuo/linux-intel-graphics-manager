package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"graphicsmanager.local/community/internal/domain/aptplan"
	"graphicsmanager.local/community/internal/platform"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

var serverHost string

func Run(role string) {
	product = role
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("Intel Graphics %s %s (%s)\n", product, version, runtime.Version())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--self-test" {
		o := "Inst libegl-mesa0 [24.3.0] (26.1.6 Deepin:ci.deepin.com [amd64])\nInst libllvm21 (1:21.1.8-2 Deepin [amd64])\n"
		c, e := aptplan.Parse(o, map[string]string{"libegl-mesa0:amd64": "24.3.0"})
		if e != nil || len(c) != 2 || c[0].Old != "24.3.0" {
			panic("parse")
		}
		if _, e = aptplan.Parse("Remv steam [1]", nil); e == nil {
			panic("removal")
		}
		if !aptplan.Equal(c, []aptplan.Change{c[1], c[0]}) {
			panic("comparison")
		}
		if n, f := platform.ParseOS("ID=linuxmint\nID_LIKE=\"ubuntu debian\"\nPRETTY_NAME=\"Linux Mint\""); n != "Linux Mint" || !strings.Contains(f, "APT") {
			panic("distro")
		}
		fmt.Println("Autoprueba OK: parser APT, bloqueo de eliminaciones, comparación de planes.")
		return
	}
	if os.Geteuid() == 0 {
		fmt.Fprintln(os.Stderr, "Ejecutar como usuario normal, sin sudo.")
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == "--migrate-manager" {
		if err := installManager(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Graphics Software: acceso actualizado.")
		return
	}
	if e := mkdir(state + "/logs"); e != nil {
		panic(e)
	}
	if len(os.Args) == 2 && os.Args[1] == "--clean-logs" {
		n := pruneOperationLogs(filepath.Join(state, "logs"), time.Now())
		fmt.Printf("Registros antiguos retirados: %d. Los archivos activos y no reconocidos se conservan.\n", n)
		return
	}
	pruneOperationLogs(filepath.Join(state, "logs"), time.Now())
	for _, a := range os.Args[1:] {
		if a == "--no-browser" {
			testMode = true
		}
	}
	path := filepath.Join(state, product+".session.json")
	lock, e := takeLock(filepath.Join(state, product+".lock"))
	if e != nil && errors.Is(e, syscall.EWOULDBLOCK) && !testMode {
		if activationErr := reactivate(path); activationErr == nil {
			return
		} else {
			for i := 0; i < 12; i++ {
				time.Sleep(250 * time.Millisecond)
				lock, e = takeLock(filepath.Join(state, product+".lock"))
				if e == nil {
					break
				}
				if !errors.Is(e, syscall.EWOULDBLOCK) {
					break
				}
			}
			if e != nil {
				if has("notify-send") {
					_, _ = capture("", nil, "notify-send", "Graphics "+product, activationErr.Error())
				}
				fmt.Fprintln(os.Stderr, activationErr)
				return
			}
		}
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, "No se pudo abrir la sesión:", e)
		os.Exit(1)
	}
	defer lock.Close()
	defer os.Remove(path)
	mode := product
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	serverHost = ln.Addr().String()
	m := &Application{token: hex.EncodeToString(b), answer: make(chan bool, 1), quit: make(chan struct{}), r: Report{Mode: mode, ApplicationVersion: version, Status: "Preparando análisis", Packages: map[string]string{}, GPUs: []GPU{}, Warnings: []string{}}}
	srv := &http.Server{Handler: http.HandlerFunc(m.serve), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	url := "http://" + serverHost + "/" + m.token + "/"
	info := sessionInfo{URL: url, PID: os.Getpid()}
	if !testMode {
		m.window = &windowController{info: info, app: m}
	}
	go srv.Serve(ln)
	defer m.closeServer(srv)
	if testMode {
		fmt.Println(url)
	} else {
		if err := m.window.activate(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		defer m.window.shutdown()
	}
	if e = saveSession(path, info); e != nil {
		fmt.Fprintln(os.Stderr, e)
		return
	}
	if !testMode {
		go m.watchSession()
	}
	m.start(Request{Action: "scan"})
	<-m.quit
	if product == "installer" && m.admin != nil {
		m.admin.Close()
	}
}
