package main

import (
	"encoding/json"
	"graphicsmanager.local/community/internal/adapters/outbound/hardware"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) != 1 {
		log.Fatal("no arguments accepted")
	}
	if !hardware.CanReadXeUsage() {
		log.Fatal("CAP_PERFMON required")
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		b, e := json.Marshal(hardware.SampleMemory())
		if e != nil {
			log.Fatal(e)
		}
		f, e := os.CreateTemp("/run/intel-graphics-telemetry", ".sample-")
		if e != nil {
			log.Fatal(e)
		}
		name := f.Name()
		if e = f.Chmod(0644); e == nil {
			_, e = f.Write(b)
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e == nil {
			e = os.Rename(name, hardware.TelemetryFile)
		}
		if e != nil {
			os.Remove(name)
			log.Fatal(e)
		}
		select {
		case <-signals:
			return
		case <-ticker.C:
		}
	}
}
