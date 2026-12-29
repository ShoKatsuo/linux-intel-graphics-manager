/* SPIR-V 1.0, OpenCL Physical64 kernel. Equivalent to:
 * out[get_global_id(0)] = (uint)get_global_id(0) * 3u + seed;
 * No runtime compiler dependency other than the Level Zero module compiler.
 */
#define SPV(op, count) (((uint32_t)(count) << 16) | (op))
static const uint32_t kernel_il[] = {
    0x07230203, 0x00010000, 0, 23, 0,
    SPV(17,2),4,                         /* OpCapability Addresses */
    SPV(17,2),6,                         /* OpCapability Kernel */
    SPV(17,2),11,                        /* OpCapability Int64 */
    SPV(14,3),2,2,                       /* OpMemoryModel Physical64 OpenCL */
    SPV(15,6),6,12,0x63656863,0x6b,11,   /* OpEntryPoint Kernel %12 "check" %11 */
    SPV(16,6),12,17,64,1,1,              /* OpExecutionMode %12 LocalSize 64 1 1 */
    SPV(71,4),11,11,28,                  /* OpDecorate %11 BuiltIn GlobalInvocationId */
    SPV(19,2),1,                         /* %1 = OpTypeVoid */
    SPV(21,4),2,32,0,                    /* %2 = OpTypeInt 32 0 */
    SPV(21,4),3,64,0,                    /* %3 = OpTypeInt 64 0 */
    SPV(23,4),4,3,3,                     /* %4 = OpTypeVector %3 3 */
    SPV(32,4),5,1,4,                     /* %5 = OpTypePointer Input %4 */
    SPV(32,4),6,5,2,                     /* %6 = OpTypePointer CrossWorkgroup %2 */
    SPV(33,5),7,1,6,2,                   /* %7 = OpTypeFunction %1 %6 %2 */
    SPV(43,4),2,8,3,                     /* %8 = OpConstant %2 3 */
    SPV(59,4),5,11,1,                    /* %11 = OpVariable %5 Input */
    SPV(54,5),1,12,0,7,                  /* %12 = OpFunction %1 None %7 */
    SPV(55,3),6,13,                      /* %13 = OpFunctionParameter %6 */
    SPV(55,3),2,14,                      /* %14 = OpFunctionParameter %2 */
    SPV(248,2),15,                       /* %15 = OpLabel */
    SPV(61,4),4,16,11,                   /* %16 = OpLoad %4 %11 */
    SPV(81,5),3,17,16,0,                 /* %17 = OpCompositeExtract %3 %16 0 */
    SPV(113,4),2,18,17,                  /* %18 = OpUConvert %2 %17 */
    SPV(132,5),2,19,18,8,                /* %19 = OpIMul %2 %18 %8 */
    SPV(128,5),2,20,19,14,               /* %20 = OpIAdd %2 %19 %14 */
    SPV(70,5),6,21,13,17,                /* %21 = OpInBoundsPtrAccessChain %6 %13 %17 */
    SPV(62,3),21,20,                     /* OpStore %21 %20 */
    SPV(253,1),                          /* OpReturn */
    SPV(56,1)                            /* OpFunctionEnd */
};
#undef SPV

typedef struct { uint32_t stype; const void *next; uint32_t format; size_t size; const unsigned char *input; const char *flags; const void *constants; } ze_module_desc;
typedef struct { uint32_t stype; const void *next; uint32_t flags; const char *name; } ze_kernel_desc;
typedef struct { uint32_t x,y,z; } ze_group_count;
static void level_zero_kernel(void *lib,handle driver,handle dev,const device_properties *p) {
    uint32_t (*groups)(handle,uint32_t*,ze_group_props*)=dlsym(lib,"zeDeviceGetCommandQueueGroupProperties");
    uint32_t (*create)(handle,const ze_context_desc*,handle*)=dlsym(lib,"zeContextCreate");
    uint32_t (*destroy)(handle)=dlsym(lib,"zeContextDestroy");
    uint32_t (*list_create)(handle,handle,const ze_queue_desc*,handle*)=dlsym(lib,"zeCommandListCreateImmediate");
    uint32_t (*list_destroy)(handle)=dlsym(lib,"zeCommandListDestroy");
    uint32_t (*alloc_device)(handle,const ze_device_alloc_desc*,size_t,size_t,handle,void**)=dlsym(lib,"zeMemAllocDevice");
    uint32_t (*alloc_host)(handle,const ze_host_alloc_desc*,size_t,size_t,void**)=dlsym(lib,"zeMemAllocHost");
    uint32_t (*release)(handle,void*)=dlsym(lib,"zeMemFree");
    uint32_t (*copy)(handle,void*,const void*,size_t,handle,uint32_t,handle*)=dlsym(lib,"zeCommandListAppendMemoryCopy");
    uint32_t (*module_create)(handle,handle,const ze_module_desc*,handle*,handle*)=dlsym(lib,"zeModuleCreate");
    uint32_t (*module_destroy)(handle)=dlsym(lib,"zeModuleDestroy");
    uint32_t (*log_string)(handle,size_t*,char*)=dlsym(lib,"zeModuleBuildLogGetString");
    uint32_t (*log_destroy)(handle)=dlsym(lib,"zeModuleBuildLogDestroy");
    uint32_t (*kernel_create)(handle,const ze_kernel_desc*,handle*)=dlsym(lib,"zeKernelCreate");
    uint32_t (*kernel_destroy)(handle)=dlsym(lib,"zeKernelDestroy");
    uint32_t (*set_group)(handle,uint32_t,uint32_t,uint32_t)=dlsym(lib,"zeKernelSetGroupSize");
    uint32_t (*set_arg)(handle,uint32_t,size_t,const void*)=dlsym(lib,"zeKernelSetArgumentValue");
    uint32_t (*launch)(handle,handle,const ze_group_count*,handle,uint32_t,handle*)=dlsym(lib,"zeCommandListAppendLaunchKernel");
    const char *stage="missing API"; int result=-1; uint32_t rc=0,n=0,ordinal=0;
    handle ctx=NULL,list=NULL,module=NULL,kernel=NULL,buildlog=NULL;
    void *device=NULL,*output=NULL;
    const size_t bytes=256u*sizeof(uint32_t); double elapsed=0;
    if(!groups||!create||!destroy||!list_create||!list_destroy||!alloc_device||!alloc_host||!release||!copy||!module_create||!module_destroy||!log_destroy||!kernel_create||!kernel_destroy||!set_group||!set_arg||!launch) goto done;
    stage="compute queue discovery";
    if((rc=groups(dev,&n,NULL))||!n||n>128) goto done;
    ze_group_props gp[128]={{0}}; for(uint32_t i=0;i<n;i++) gp[i].stype=6;
    if((rc=groups(dev,&n,gp))||n>128) goto done;
    for(ordinal=0;ordinal<n;ordinal++) if(gp[ordinal].queues&&(gp[ordinal].flags&1u)) break;
    if(ordinal==n) goto done;
    ze_context_desc cd={.stype=0xd}; ze_queue_desc qd={.stype=0xe,.ordinal=ordinal,.mode=1};
    ze_device_alloc_desc dd={.stype=0x15}; ze_host_alloc_desc hd={.stype=0x16};
    ze_module_desc md={.stype=0x1b,.format=0,.size=sizeof(kernel_il),.input=(const unsigned char*)kernel_il,.flags=""};
    ze_kernel_desc kd={.stype=0x1d,.name="check"}; ze_group_count gc={4,1,1};
    result=0;
    stage="context creation"; if((rc=create(driver,&cd,&ctx))||!ctx) goto done;
    stage="command list"; if((rc=list_create(ctx,dev,&qd,&list))||!list) goto done;
    stage="module compilation"; if((rc=module_create(ctx,dev,&md,&module,&buildlog))||!module) goto done;
    stage="kernel creation"; if((rc=kernel_create(module,&kd,&kernel))||!kernel) goto done;
    stage="group size"; if((rc=set_group(kernel,64,1,1))) goto done;
    stage="device allocation"; if((rc=alloc_device(ctx,&dd,bytes,64,dev,&device))||!device) goto done;
    stage="host allocation"; if((rc=alloc_host(ctx,&hd,bytes,64,&output))||!output) goto done;
    stage="buffer argument"; if((rc=set_arg(kernel,0,sizeof(device),&device))) goto done;
    for(uint32_t pass=0;pass<2;pass++) {
        uint32_t seed=pass?12345:7;
        memset(output,0,bytes);
        stage="initialize device memory"; if((rc=copy(list,device,output,bytes,NULL,0,NULL))) goto done;
        stage="seed argument"; if((rc=set_arg(kernel,1,sizeof(seed),&seed))) goto done;
        double start=transfer_time(); stage="kernel dispatch";
        if((rc=launch(list,kernel,&gc,NULL,0,NULL))) goto done;
        elapsed+=transfer_time()-start;
        stage="kernel readback"; if((rc=copy(list,output,device,bytes,NULL,0,NULL))) goto done;
        stage="kernel result mismatch";
        for(uint32_t i=0;i<256;i++) if(((uint32_t*)output)[i]!=i*3+seed) goto done;
    }
    if(elapsed<=0) { result=-1;stage="timer unavailable";goto done; }
    result=1;
done:
    if(buildlog) {
        size_t size=0;
        if(result!=1&&log_string&&!log_string(buildlog,&size,NULL)&&size>0&&size<=16384) {
            char *message=calloc(size+1,1);
            if(message) { if(!log_string(buildlog,&size,message)) fprintf(stderr,"Level Zero module log: %s\n",message); free(message); }
        }
        log_destroy(buildlog);
    }
    if(list) list_destroy(list);
    if(kernel) kernel_destroy(kernel);
    if(module) module_destroy(module);
    if(output) release(ctx,output);
    if(device) release(ctx,device);
    if(ctx) destroy(ctx);
    if(result==1) printf("LEVEL_ZERO_KERNEL PASS 512 %.6f %.*s\n",elapsed*500,255,p->name);
    else printf("LEVEL_ZERO_KERNEL %s %s (0x%08x) | %.*s\n",result==0?"FAIL":"SKIP",stage,rc,255,p->name);
}
