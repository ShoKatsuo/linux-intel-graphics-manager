#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include <string.h>
typedef void *H;
typedef struct { uint32_t stype; void *next; uint32_t type,vendor,device,flags,subdevice,clock; uint64_t max_alloc; uint32_t contexts,priority,threads,simd,eus,subslices,slices; uint64_t timer; uint32_t timestamp_bits,kernel_timestamp_bits; unsigned char uuid[16]; char name[256]; } props;
typedef struct { uint32_t stype; void *next; uint32_t flags; size_t fill_size; uint32_t queues; } group;
uint32_t zeInit(uint32_t flags){return flags!=1;}
uint32_t zeDriverGet(uint32_t *n,H *p){*n=1;if(p)*p=(H)1;return 0;}
uint32_t zeDeviceGet(H d,uint32_t *n,H *p){(void)d;*n=1;if(p)*p=(H)2;return 0;}
uint32_t zeDeviceGetProperties(H d,props *p){(void)d;p->type=1;p->vendor=0x8086;p->device=0x1234;p->max_alloc=67108864;strcpy(p->name,"Mock Intel GPU");return 0;}
uint32_t zeDriverGetApiVersion(H d,uint32_t *v){(void)d;*v=65536;return 0;}
uint32_t zeDeviceGetCommandQueueGroupProperties(H d,uint32_t *n,group *p){(void)d;*n=1;if(p){p->flags=3;p->queues=1;}return 0;}
uint32_t zeContextCreate(H d,const void *x,H *p){(void)d;(void)x;*p=(H)3;return 0;}
uint32_t zeContextDestroy(H h){(void)h;return 0;}
uint32_t zeCommandListCreateImmediate(H c,H d,const void *x,H *p){(void)c;(void)d;(void)x;*p=(H)4;return 0;}
uint32_t zeCommandListDestroy(H h){(void)h;return 0;}
uint32_t zeMemAllocDevice(H c,const void *desc,size_t n,size_t a,H d,void **p){(void)c;(void)desc;(void)a;(void)d;*p=malloc(n);return !*p;}
uint32_t zeMemAllocHost(H c,const void *desc,size_t n,size_t a,void **p){(void)c;(void)desc;(void)a;*p=malloc(n);return !*p;}
uint32_t zeMemFree(H c,void *p){(void)c;free(p);return 0;}
uint32_t zeCommandListAppendMemoryCopy(H l,void *dst,const void *src,size_t n,H event,uint32_t w,H *wait){(void)l;(void)event;(void)w;(void)wait;memcpy(dst,src,n);static int calls=0; calls++; if(getenv("MOCK_CORRUPT")&&calls%2==0)((unsigned char*)dst)[0]^=1; return 0;}
/* Mock API validates host-side dispatch and injects corrupted results. It does
 * not execute or validate the SPIR-V instruction stream. */
typedef struct { uint32_t stype; const void *next; uint32_t format; size_t size; const unsigned char *input; const char *flags; const void *constants; } module_desc;
typedef struct { uint32_t stype; const void *next; uint32_t flags; const char *name; } kernel_desc;
typedef struct { uint32_t x,y,z; } group_count;
static uint32_t *kernel_buffer;
static uint32_t kernel_seed;
uint32_t zeModuleCreate(H c,H d,const module_desc *desc,H *m,H *log){(void)c;(void)d;*log=NULL;if(desc->stype!=0x1b||desc->format||desc->size<20||!desc->input||memcmp(desc->input,"\x03\x02\x23\x07",4))return 1;*m=(H)5;return 0;}
uint32_t zeModuleDestroy(H h){(void)h;return 0;}
uint32_t zeModuleBuildLogDestroy(H h){(void)h;return 0;}
uint32_t zeKernelCreate(H m,const kernel_desc *desc,H *k){if(m!=(H)5||desc->stype!=0x1d||strcmp(desc->name,"check"))return 1;*k=(H)6;return 0;}
uint32_t zeKernelDestroy(H h){(void)h;return 0;}
uint32_t zeKernelSetGroupSize(H k,uint32_t x,uint32_t y,uint32_t z){return k!=(H)6||x!=64||y!=1||z!=1;}
uint32_t zeKernelSetArgumentValue(H k,uint32_t i,size_t n,const void *value){if(k!=(H)6)return 1;if(i==0&&n==sizeof(void*))memcpy(&kernel_buffer,value,n);else if(i==1&&n==sizeof(uint32_t))memcpy(&kernel_seed,value,n);else return 1;return 0;}
uint32_t zeCommandListAppendLaunchKernel(H l,H k,const group_count *g,H e,uint32_t n,H *w){(void)e;(void)n;(void)w;if(l!=(H)4||k!=(H)6||!kernel_buffer||g->x!=4||g->y!=1||g->z!=1)return 1;for(uint32_t i=0;i<256;i++)kernel_buffer[i]=i*3+kernel_seed;if(getenv("MOCK_KERNEL_CORRUPT"))kernel_buffer[255]^=1;return 0;}
