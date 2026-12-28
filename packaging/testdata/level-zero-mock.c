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
uint32_t zeDeviceGetCommandQueueGroupProperties(H d,uint32_t *n,group *p){(void)d;*n=1;if(p){p->flags=2;p->queues=1;}return 0;}
uint32_t zeContextCreate(H d,const void *x,H *p){(void)d;(void)x;*p=(H)3;return 0;}
uint32_t zeContextDestroy(H h){(void)h;return 0;}
uint32_t zeCommandListCreateImmediate(H c,H d,const void *x,H *p){(void)c;(void)d;(void)x;*p=(H)4;return 0;}
uint32_t zeCommandListDestroy(H h){(void)h;return 0;}
uint32_t zeMemAllocDevice(H c,const void *desc,size_t n,size_t a,H d,void **p){(void)c;(void)desc;(void)a;(void)d;*p=malloc(n);return !*p;}
uint32_t zeMemAllocHost(H c,const void *desc,size_t n,size_t a,void **p){(void)c;(void)desc;(void)a;*p=malloc(n);return !*p;}
uint32_t zeMemFree(H c,void *p){(void)c;free(p);return 0;}
uint32_t zeCommandListAppendMemoryCopy(H l,void *dst,const void *src,size_t n,H event,uint32_t w,H *wait){(void)l;(void)event;(void)w;(void)wait;memcpy(dst,src,n);static int calls=0; calls++; if(getenv("MOCK_CORRUPT")&&calls%2==0)((unsigned char*)dst)[0]^=1; return 0;}
