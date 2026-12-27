package app

import (
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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
 }catch(e){out.textContent='UNVERIFIED';}finally{if(device)device.destroy();}})();</script>`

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
func (m *Application) healthNativeWebGPU(tool, dir string) HealthCheck {
	path := filepath.Join(dir, "webgpu.html")
	if e := os.WriteFile(path, []byte(webGPUProbePage), 0600); e != nil {
		return webGPUResult("", e)
	}
	u := url.URL{Scheme: "file", Path: path}
	out, e := isolatedProbe(tool, "--headless", "--enable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--disable-component-update", "--disable-sync", "--disable-extensions", "--user-data-dir="+filepath.Join(dir, "webgpu-profile"), "--virtual-time-budget=5000", "--dump-dom", u.String())
	m.log(out)
	return webGPUResult(out, e)
}
