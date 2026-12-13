/* Minimal native API enumeration. ABI declarations follow the public Level Zero
 * 1.0 device properties and OpenCL 1.0 specifications; no external app is used.
 * https://oneapi-src.github.io/level-zero-spec/
 * https://registry.khronos.org/OpenCL/
 */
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

static int level_zero(void) {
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
            found++;
        }
    }
done:
    dlclose(lib);
    return found;
}

static int opencl(void) {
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
            found++;
        }
    }
done:
    dlclose(lib);
    return found;
}

int main(void) {
    int ze = level_zero(), cl = opencl();
    printf("Level Zero Intel GPUs: %d; OpenCL Intel GPUs: %d\n", ze, cl);
    return ze > 0 && cl > 0 ? EXIT_SUCCESS : EXIT_FAILURE;
}
