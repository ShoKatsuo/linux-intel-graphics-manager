/* Minimal native API enumeration. ABI declarations follow the public Level Zero
 * 1.0 device properties and OpenCL 1.0 specifications; no external app is used.
 * https://oneapi-src.github.io/level-zero-spec/
 * https://registry.khronos.org/OpenCL/
 */
#define _POSIX_C_SOURCE 200809L
#include <dlfcn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef void *handle;
typedef struct {
    uint32_t stype; void *next;
    uint32_t type, vendor, device, flags, subdevice, clock;
    uint64_t max_alloc;
    uint32_t contexts, priority, threads, simd, eus, subslices, slices;
    uint64_t timer;
    uint32_t timestamp_bits, kernel_timestamp_bits;
    unsigned char uuid[16];
    char name[256];
} device_properties;

#include "level-zero-workload.h"
#include "level-zero-kernel.h"

static int level_zero(int functional) {
    void *lib = dlopen("libze_loader.so.1", RTLD_NOW | RTLD_LOCAL);
    if (!lib) { fprintf(stderr, "Level Zero: %s\n", dlerror()); return 0; }
    uint32_t (*init)(uint32_t) = dlsym(lib, "zeInit");
    uint32_t (*drivers)(uint32_t *, handle *) = dlsym(lib, "zeDriverGet");
    uint32_t (*devices)(handle, uint32_t *, handle *) = dlsym(lib, "zeDeviceGet");
    uint32_t (*properties)(handle, device_properties *) = dlsym(lib, "zeDeviceGetProperties");
    uint32_t (*version)(handle, uint32_t *) = dlsym(lib, "zeDriverGetApiVersion");
    int found = 0;
    uint32_t n = 0;
    if (!init || !drivers || !devices || !properties || init(1) || drivers(&n, NULL) || !n || n > 256) goto done;
    handle ds[256];
    if (drivers(&n, ds) || n > 256) goto done;
    for (uint32_t i = 0; i < n; i++) {
        uint32_t count = 0, api = 0;
        if (devices(ds[i], &count, NULL) || count > 256 || !count) continue;
        handle gs[256];
        if (devices(ds[i], &count, gs) || count > 256) continue;
        if (version) (void)version(ds[i], &api);
        for (uint32_t j = 0; j < count; j++) {
            device_properties p = { .stype = 3 };
            if (properties(gs[j], &p) || p.type != 1 || p.vendor != 0x8086) continue;
            printf("LEVEL_ZERO_GPU %04x:%04x API %u.%u %.*s\n", p.vendor, p.device, api >> 16, api & 0xffff, 255, p.name);
            if (functional == 1) (void)level_zero_memory(lib, ds[i], gs[j], &p);
            if (functional == 2) level_zero_kernel(lib, ds[i], gs[j], &p);
            found++;
        }
    }
done:
    dlclose(lib);
    return found;
}

/* OpenCL 1.2: execute a small deterministic kernel on an Intel GPU only. */
static int opencl_kernel(void *lib, handle dev) {
    handle (*context)(const intptr_t *, uint32_t, const handle *, void (*)(const char *, const void *, size_t, void *), void *, int32_t *) = dlsym(lib, "clCreateContext");
    handle (*queue)(handle, handle, uint64_t, int32_t *) = dlsym(lib, "clCreateCommandQueue");
    handle (*buffer)(handle, uint64_t, size_t, void *, int32_t *) = dlsym(lib, "clCreateBuffer");
    handle (*program)(handle, uint32_t, const char **, const size_t *, int32_t *) = dlsym(lib, "clCreateProgramWithSource");
    int32_t (*build)(handle, uint32_t, const handle *, const char *, void (*)(handle, void *), void *) = dlsym(lib, "clBuildProgram");
    handle (*kernel)(handle, const char *, int32_t *) = dlsym(lib, "clCreateKernel");
    int32_t (*arg)(handle, uint32_t, size_t, const void *) = dlsym(lib, "clSetKernelArg");
    int32_t (*dispatch)(handle, handle, uint32_t, const size_t *, const size_t *, const size_t *, uint32_t, const handle *, handle *) = dlsym(lib, "clEnqueueNDRangeKernel");
    int32_t (*readback)(handle, handle, uint32_t, size_t, size_t, void *, uint32_t, const handle *, handle *) = dlsym(lib, "clEnqueueReadBuffer");
    int32_t (*release_context)(handle) = dlsym(lib, "clReleaseContext");
    int32_t (*release_queue)(handle) = dlsym(lib, "clReleaseCommandQueue");
    int32_t (*release_buffer)(handle) = dlsym(lib, "clReleaseMemObject");
    int32_t (*release_program)(handle) = dlsym(lib, "clReleaseProgram");
    int32_t (*release_kernel)(handle) = dlsym(lib, "clReleaseKernel");
    if (!context || !queue || !buffer || !program || !build || !kernel || !arg || !dispatch || !readback || !release_context || !release_queue || !release_buffer || !release_program || !release_kernel) return -1;
    const char *source = "__kernel void check(__global uint *out) { size_t i = get_global_id(0); out[i] = (uint)(i * 3 + 7); }";
    uint32_t data[256] = {0}; size_t work = 256; int32_t err = 0;
    handle ctx = NULL, q = NULL, mem = NULL, p = NULL, k = NULL;
    int result = 0;
    ctx = context(NULL, 1, &dev, NULL, NULL, &err); if (!ctx || err) goto done;
    q = queue(ctx, dev, 0, &err); if (!q || err) goto done;
    mem = buffer(ctx, 1, sizeof(data), NULL, &err); if (!mem || err) goto done;
    p = program(ctx, 1, &source, NULL, &err); if (!p || err || build(p, 1, &dev, NULL, NULL, NULL)) goto done;
    k = kernel(p, "check", &err); if (!k || err || arg(k, 0, sizeof(mem), &mem)) goto done;
    if (dispatch(q, k, 1, NULL, &work, NULL, 0, NULL, NULL) || readback(q, mem, 1, 0, sizeof(data), data, 0, NULL, NULL)) goto done;
    for (uint32_t i = 0; i < 256; i++) if (data[i] != i * 3 + 7) goto done;
    result = 1;
done:
    if (k) release_kernel(k);
    if (p) release_program(p);
    if (mem) release_buffer(mem);
    if (q) release_queue(q);
    if (ctx) release_context(ctx);
    return result;
}

static int opencl(int functional) {
    void *lib = dlopen("libOpenCL.so.1", RTLD_NOW | RTLD_LOCAL);
    if (!lib) { fprintf(stderr, "OpenCL: %s\n", dlerror()); return 0; }
    int32_t (*platforms)(uint32_t, handle *, uint32_t *) = dlsym(lib, "clGetPlatformIDs");
    int32_t (*devices)(handle, uint64_t, uint32_t, handle *, uint32_t *) = dlsym(lib, "clGetDeviceIDs");
    int32_t (*info)(handle, uint32_t, size_t, void *, size_t *) = dlsym(lib, "clGetDeviceInfo");
    int found = 0;
    uint32_t n = 0;
    if (!platforms || !devices || !info || platforms(0, NULL, &n) || !n || n > 256) goto done;
    handle ps[256];
    if (platforms(n, ps, NULL)) goto done;
    for (uint32_t i = 0; i < n; i++) {
        uint32_t count = 0;
        if (devices(ps[i], 4, 0, NULL, &count) || !count || count > 256) continue;
        handle gs[256];
        if (devices(ps[i], 4, count, gs, NULL)) continue;
        for (uint32_t j = 0; j < count; j++) {
            uint32_t vendor = 0;
            char name[256] = {0};
            if (info(gs[j], 0x1001, sizeof(vendor), &vendor, NULL) || vendor != 0x8086) continue;
            (void)info(gs[j], 0x102b, sizeof(name), name, NULL);
            printf("OPENCL_GPU %04x %.*s\n", vendor, 255, name);
            if (functional) {
                int result = opencl_kernel(lib, gs[j]);
                printf("OPENCL_KERNEL %s %.*s\n", result > 0 ? "PASS" : result == 0 ? "FAIL" : "SKIP", 255, name);
            }
            found++;
        }
    }
done:
    dlclose(lib);
    return found;
}

int main(int argc, char **argv) {
    if (argc > 2 || (argc == 2 && strcmp(argv[1], "--functional") && strcmp(argv[1], "--memory") && strcmp(argv[1], "--level-zero-kernel"))) return EXIT_FAILURE;
    if (argc == 2 && !strcmp(argv[1], "--memory")) {
        int ze = level_zero(1);
        printf("Level Zero Intel GPUs: %d; memory test completed\n", ze);
        return ze > 0 ? EXIT_SUCCESS : EXIT_FAILURE;
    }
    if (argc == 2 && !strcmp(argv[1], "--level-zero-kernel")) {
        int ze = level_zero(2);
        printf("Level Zero Intel GPUs: %d; kernel test completed\n", ze);
        return ze > 0 ? EXIT_SUCCESS : EXIT_FAILURE;
    }
    int functional = argc == 2;
    int ze = level_zero(0), cl = opencl(functional);
    printf("Level Zero Intel GPUs: %d; OpenCL Intel GPUs: %d\n", ze, cl);
    return ze > 0 && cl > 0 ? EXIT_SUCCESS : EXIT_FAILURE;
}
