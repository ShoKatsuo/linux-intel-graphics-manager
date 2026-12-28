/* Level Zero core ABI subset; descriptors follow ze_api.h. The workload is
 * bounded and uses synchronous immediate commands (no privileged access). */
#include <time.h>

typedef struct { uint32_t stype; void *next; uint32_t flags; } ze_context_desc;
typedef struct { uint32_t stype; void *next; uint32_t flags; size_t fill_size; uint32_t queues; } ze_group_props;
typedef struct { uint32_t stype; const void *next; uint32_t ordinal,index,flags,mode,priority; } ze_queue_desc;
typedef struct { uint32_t stype; const void *next; uint32_t flags,ordinal; } ze_device_alloc_desc;
typedef struct { uint32_t stype; const void *next; uint32_t flags; } ze_host_alloc_desc;
static double transfer_time(void) { struct timespec t; return clock_gettime(CLOCK_MONOTONIC,&t)==0?t.tv_sec+t.tv_nsec/1e9:0; }
static int level_zero_memory(void *lib,handle driver,handle dev,const device_properties *p) {
    uint32_t (*groups)(handle,uint32_t*,ze_group_props*)=dlsym(lib,"zeDeviceGetCommandQueueGroupProperties");
    uint32_t (*create)(handle,const ze_context_desc*,handle*)=dlsym(lib,"zeContextCreate");
    uint32_t (*destroy)(handle)=dlsym(lib,"zeContextDestroy");
    uint32_t (*list_create)(handle,handle,const ze_queue_desc*,handle*)=dlsym(lib,"zeCommandListCreateImmediate");
    uint32_t (*list_destroy)(handle)=dlsym(lib,"zeCommandListDestroy");
    uint32_t (*alloc_device)(handle,const ze_device_alloc_desc*,size_t,size_t,handle,void**)=dlsym(lib,"zeMemAllocDevice");
    uint32_t (*alloc_host)(handle,const ze_host_alloc_desc*,size_t,size_t,void**)=dlsym(lib,"zeMemAllocHost");
    uint32_t (*release)(handle,void*)=dlsym(lib,"zeMemFree");
    uint32_t (*copy)(handle,void*,const void*,size_t,handle,uint32_t,handle*)=dlsym(lib,"zeCommandListAppendMemoryCopy");
    const char *stage="missing API"; int result=-1; uint32_t rc=0,n=0,ordinal=0;
    handle ctx=NULL,list=NULL; void *device=NULL,*input=NULL,*output=NULL;
    const size_t bytes=16u*1024u*1024u; double total=0;
    if(!groups||!create||!destroy||!list_create||!list_destroy||!alloc_device||!alloc_host||!release||!copy) goto done;
    if(p->max_alloc<bytes) { stage="allocation limit"; goto done; }
    stage="queue group discovery";
    if((rc=groups(dev,&n,NULL))||n==0||n>128) goto done;
    ze_group_props gp[128]={{0}}; for(uint32_t i=0;i<n;i++) gp[i].stype=6;
    if((rc=groups(dev,&n,gp))||n>128) goto done;
    for(ordinal=0;ordinal<n;ordinal++) if(gp[ordinal].queues&&(gp[ordinal].flags&2u)) break;
    if(ordinal==n) for(ordinal=0;ordinal<n;ordinal++) if(gp[ordinal].queues&&(gp[ordinal].flags&1u)) break;
    if(ordinal==n) goto done;
    ze_context_desc cd={.stype=0xd}; ze_queue_desc qd={.stype=0xe,.ordinal=ordinal,.mode=1};
    ze_device_alloc_desc dd={.stype=0x15}; ze_host_alloc_desc hd={.stype=0x16};
    stage="context creation"; if((rc=create(driver,&cd,&ctx))||!ctx) goto done;
    stage="command list"; if((rc=list_create(ctx,dev,&qd,&list))||!list) goto done;
    stage="device allocation"; if((rc=alloc_device(ctx,&dd,bytes,64,dev,&device))||!device) goto done;
    stage="host allocation"; if((rc=alloc_host(ctx,&hd,bytes,64,&input))||!input||(rc=alloc_host(ctx,&hd,bytes,64,&output))||!output) goto done;
    result=0;
    for(uint32_t pass=0;pass<2;pass++) {
        uint32_t *src=input,*dst=output;
        for(size_t i=0;i<bytes/sizeof(*src);i++) src[i]=((uint32_t)i*2654435761u)^(pass?0xaaaaaaaa:0x55555555);
        memset(output,0,bytes);
        double start=transfer_time(); stage="host to device copy";
        if((rc=copy(list,device,input,bytes,NULL,0,NULL))) goto done;
        stage="device to host copy"; if((rc=copy(list,output,device,bytes,NULL,0,NULL))) goto done;
        total+=transfer_time()-start;
        stage="data mismatch"; if(memcmp(src,dst,bytes)) goto done;
    }
    if(total<=0) { result=-1;stage="timer unavailable";goto done; }
    result=1;
done:
    /* In synchronous mode every successful append has completed. Process-level
     * timeout handles a hung driver, rather than retrying an unfinished queue. */
    if(list) list_destroy(list);
    if(output) release(ctx,output);
    if(input) release(ctx,input);
    if(device) release(ctx,device);
    if(ctx) destroy(ctx);
    if(result==1) printf("LEVEL_ZERO_MEMORY PASS %zu %.3f %.*s\n",bytes,(4.0*bytes)/(total*1024*1024),255,p->name);
    else printf("LEVEL_ZERO_MEMORY %s %s (0x%08x) | %.*s\n",result==0?"FAIL":"SKIP",stage,rc,255,p->name);
    return result;
}
