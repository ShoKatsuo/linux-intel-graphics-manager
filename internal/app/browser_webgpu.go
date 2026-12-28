package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// WebGPU is optional. Do not enable experimental switches or bypass browser
// blocklists to manufacture a positive result. The test dispatches a compute
// shader, maps the readback buffer and checks all four values.
const webGPUProbePage = `<!doctype html><meta charset="utf-8"><pre id="igm-webgpu">PENDING</pre><script>
(async()=>{const out=document.getElementById('igm-webgpu');let device;try{
 if(!navigator.gpu){out.textContent='UNAVAILABLE';return;}
 const adapter=await navigator.gpu.requestAdapter();if(!adapter){out.textContent='NO_ADAPTER';return;}
 const info=adapter.info||{};if(info.isFallbackAdapter||adapter.isFallbackAdapter){out.textContent='SOFTWARE';return;}
 device=await adapter.requestDevice();const storage=device.createBuffer({size:16,usage:GPUBufferUsage.STORAGE|GPUBufferUsage.COPY_SRC});
 const readback=device.createBuffer({size:16,usage:GPUBufferUsage.COPY_DST|GPUBufferUsage.MAP_READ});
 const shader=device.createShaderModule({code:'@group(0) @binding(0) var<storage, read_write> data: array<u32>; @compute @workgroup_size(4) fn main(@builtin(global_invocation_id) id: vec3<u32>) { data[id.x] = (id.x + 1u) * 2u; }'});
 const pipe=device.createComputePipeline({layout:'auto',compute:{module:shader,entryPoint:'main'}});
 const bind=device.createBindGroup({layout:pipe.getBindGroupLayout(0),entries:[{binding:0,resource:{buffer:storage}}]});
 const encoder=device.createCommandEncoder();const pass=encoder.beginComputePass();pass.setPipeline(pipe);pass.setBindGroup(0,bind);pass.dispatchWorkgroups(1);pass.end();encoder.copyBufferToBuffer(storage,0,readback,0,16);device.queue.submit([encoder.finish()]);
 await readback.mapAsync(GPUMapMode.READ);const values=new Uint32Array(readback.getMappedRange());const valid=values.length===4&&Array.from(values).every((v,i)=>v===2*(i+1));readback.unmap();storage.destroy();readback.destroy();
 out.textContent=valid?'COMPUTE_OK|'+(info.vendor||'')+'|'+(info.device||''):'BAD_RESULT';
 }catch(e){out.textContent='UNVERIFIED';}finally{if(device)device.destroy();await fetch('result',{method:'POST',body:out.textContent,cache:'no-store'}).catch(()=>{});}})();</script>`

var webGPUResultPattern = regexp.MustCompile(`(?s)<pre id="igm-webgpu">([^<]{1,512})</pre>`)

func webGPUResult(out string, e error) HealthCheck {
	result := healthResult(healthSkip, "WebGPU no está disponible o no devolvió un resultado verificable en esta sesión de prueba.", "WebGPU")
	result.Name = "WebGPU"
	if e != nil {
		return result
	}
	m := webGPUResultPattern.FindStringSubmatch(out)
	if len(m) != 2 {
		return result
	}
	value := html.UnescapeString(m[1])
	switch value {
	case "NO_ADAPTER":
		result.Detail = "El navegador no ofreció un adaptador WebGPU en esta sesión; no demuestra un fallo del controlador."
		return result
	case "UNAVAILABLE":
		result.Detail = "WebGPU no está disponible en esta sesión del navegador."
		return result
	case "PENDING":
		result.Detail = "La prueba WebGPU no terminó dentro del tiempo permitido."
		return result
	case "SOFTWARE":
		result.State = healthInfo
		result.Detail = "WebGPU seleccionó un adaptador de respaldo; no se confirmó aceleración Intel."
		return result
	case "BAD_RESULT":
		result.State = healthFail
		result.Detail = "El resultado del cálculo WebGPU no coincide con los valores esperados."
		return result
	}
	if strings.HasPrefix(value, "COMPUTE_OK|") {
		parts := strings.Split(value, "|")
		if len(parts) != 3 {
			return result
		}
		vendor := strings.ToLower(strings.TrimSpace(parts[1]))
		result.Evidence = "WebGPU · " + parts[1] + " " + parts[2]
		if vendor == "intel" || vendor == "0x8086" || vendor == "8086" {
			result.State = healthPass
			result.Detail = "WebGPU ejecutó un cálculo y verificó sus cuatro valores con un adaptador Intel."
		} else {
			result.State = healthInfo
			result.Detail = "WebGPU completó el cálculo, pero no se confirmó que el adaptador sea Intel."
		}
	}
	return result
}

// The page sends its final result back to a private loopback HTTP endpoint.
// Unlike --dump-dom and virtual time, this waits for actual GPU completion.
func webGPUProbeHandler(prefix string, results chan<- string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch {
		case r.URL.Path == prefix && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; connect-src 'self'")
			_, _ = io.WriteString(w, webGPUProbePage)
		case r.URL.Path == prefix+"result" && r.Method == http.MethodPost:
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
			value := string(b)
			if err != nil || value == "" || value == "PENDING" || strings.ContainsAny(value, "\r\n<>\x00") {
				http.Error(w, "invalid result", http.StatusBadRequest)
				return
			}
			switch value {
			case "UNAVAILABLE", "NO_ADAPTER", "SOFTWARE", "BAD_RESULT", "UNVERIFIED":
			default:
				if !strings.HasPrefix(value, "COMPUTE_OK|") || len(strings.Split(value, "|")) != 3 {
					http.Error(w, "invalid result", http.StatusBadRequest)
					return
				}
			}
			select {
			case results <- value:
			default:
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	})
	return mux
}

func (m *Application) healthNativeWebGPU(tool, dir string) HealthCheck {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return webGPUResult("", err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return webGPUResult("", err)
	}
	prefix := "/" + hex.EncodeToString(token[:]) + "/"
	results := make(chan string, 1)
	server := &http.Server{Handler: webGPUProbeHandler(prefix, results), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, MaxHeaderBytes: 8192}
	defer server.Close()
	go func() { _ = server.Serve(listener) }()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, "--headless", "--enable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--disable-component-update", "--disable-sync", "--disable-extensions", "--no-proxy-server", "--user-data-dir="+filepath.Join(dir, "webgpu-profile"), "http://"+listener.Addr().String()+prefix)
	cmd.Env = baseEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 3 * time.Second
	if err = cmd.Start(); err != nil {
		return webGPUResult("", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var value string
	select {
	case value = <-results:
		cancel()
		<-done
	case err = <-done:
		select {
		case value = <-results:
		default:
			m.log(fmt.Sprintf("WebGPU: browser exited without a final result (%v)", err))
			return webGPUResult("", err)
		}
	case <-ctx.Done():
		<-done
		value = "PENDING"
	}
	m.log("WebGPU: " + value)
	return webGPUResult(`<pre id="igm-webgpu">`+html.EscapeString(value)+`</pre>`, nil)
}
