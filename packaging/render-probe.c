/* Bounded offscreen OpenGL workload, tied to an EGL DRM render node.
 * EGL_EXT_device_enumeration, EGL_EXT_device_drm_render_node and
 * EGL_EXT_platform_device. No display server or external application needed.
 */
#define _POSIX_C_SOURCE 200809L
#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <sys/stat.h>

typedef void *H;
typedef unsigned int U;
#include "render-shaders.h"
static double now(void) { struct timespec t; if (clock_gettime(CLOCK_MONOTONIC, &t)) return 0; return t.tv_sec + t.tv_nsec / 1e9; }
static int compare(const void *a,const void *b) { double x=*(const double*)a,y=*(const double*)b; return (x>y)-(x<y); }
static int same_node(const char *a,const char *b) { struct stat x,y; return a && b && !stat(a,&x) && !stat(b,&y) && S_ISCHR(x.st_mode) && S_ISCHR(y.st_mode) && x.st_rdev==y.st_rdev; }
static int software(const char *s) { return !s || strstr(s,"llvmpipe") || strstr(s,"softpipe") || strstr(s,"Software") || strstr(s,"software") || strstr(s,"SwiftShader"); }
static int run(const char *node,int shaders) {
    void *lib=dlopen("libEGL.so.1",RTLD_NOW|RTLD_LOCAL), *gl=NULL;
    if (!lib) { puts("GL_PROBE SKIP EGL loader unavailable"); return 0; }
    H (*proc)(const char*)=dlsym(lib,"eglGetProcAddress");
    U (*init)(H,int*,int*)=dlsym(lib,"eglInitialize");
    U (*bind)(U)=dlsym(lib,"eglBindAPI");
    U (*choose)(H,const int*,H*,int,int*)=dlsym(lib,"eglChooseConfig");
    H (*surface)(H,H,const int*)=dlsym(lib,"eglCreatePbufferSurface");
    H (*context)(H,H,H,const int*)=dlsym(lib,"eglCreateContext");
    U (*current)(H,H,H,H)=dlsym(lib,"eglMakeCurrent");
    U (*destroy_surface)(H,H)=dlsym(lib,"eglDestroySurface");
    U (*destroy_context)(H,H)=dlsym(lib,"eglDestroyContext");
    U (*terminate)(H)=dlsym(lib,"eglTerminate");
    H display=NULL, surf=NULL, ctx=NULL; int initialized=0, result=0;
    U program=0; void (*use_program)(U)=NULL; void (*delete_program)(U)=NULL;
    const char *reason="EGL device extensions unavailable";
    if (!proc||!init||!bind||!choose||!surface||!context||!current||!destroy_surface||!destroy_context||!terminate) goto done;
    U (*devices)(int,H*,int*)=proc("eglQueryDevicesEXT");
    const char *(*device_string)(H,int)=proc("eglQueryDeviceStringEXT");
    H (*platform)(U,H,const int*)=proc("eglGetPlatformDisplayEXT");
    if (!devices||!device_string||!platform) goto done;
    H found[64]; int n=0; reason="EGL could not identify the selected DRM render node";
    if (!devices(64,found,&n)||n<1||n>64) goto done;
    for(int i=0;i<n;i++) if(same_node(node,device_string(found[i],0x3377))) { display=platform(0x313f,found[i],NULL); break; }
    if(!display) goto done;
    reason="EGL device context unavailable";
    if(!init(display,NULL,NULL)) goto done;
    initialized=1;
    if(!bind(0x30a2)) goto done; /* EGL_OPENGL_API */
    const int attrs[]={0x3033,1,0x3040,8,0x3024,8,0x3023,8,0x3022,8,0x3038};
    H config=NULL; int count=0;
    if(!choose(display,attrs,&config,1,&count)||count!=1) goto done;
    const int dimensions[]={0x3057,512,0x3056,512,0x3038}, end[]={0x3038};
    surf=surface(display,config,dimensions); ctx=context(display,config,NULL,end);
    if(!surf||!ctx||!current(display,surf,surf,ctx)) goto done;
    gl=dlopen("libGL.so.1",RTLD_NOW|RTLD_LOCAL); reason="OpenGL entry points unavailable";
    if(!gl) goto done;
    const unsigned char *(*get_string)(U)=dlsym(gl,"glGetString");
    U (*error)(void)=dlsym(gl,"glGetError");
    void (*viewport)(int,int,int,int)=dlsym(gl,"glViewport");
    void (*clear_color)(float,float,float,float)=dlsym(gl,"glClearColor");
    void (*clear)(U)=dlsym(gl,"glClear");
    void (*begin)(U)=dlsym(gl,"glBegin"); void (*end_draw)(void)=dlsym(gl,"glEnd");
    void (*color)(float,float,float)=dlsym(gl,"glColor3f");
    void (*vertex)(float,float)=dlsym(gl,"glVertex2f");
    void (*finish)(void)=dlsym(gl,"glFinish");
    void (*read_pixels)(int,int,int,int,U,U,void*)=dlsym(gl,"glReadPixels");
    if(!get_string||!error||!viewport||!clear_color||!clear||!begin||!end_draw||!color||!vertex||!finish||!read_pixels) goto done;
    const char *renderer=(const char*)get_string(0x1f01),*vendor=(const char*)get_string(0x1f00);
    reason="Intel hardware renderer not confirmed";
    if(software(renderer)||!vendor||(!strstr(renderer,"Intel")&&!strstr(vendor,"Intel"))) goto done;
    printf("GL_RENDERER %s\n",renderer);
    viewport(0,0,512,512);
    if(shaders) {
        use_program=dlsym(gl,"glUseProgram");delete_program=dlsym(gl,"glDeleteProgram");
        reason="GLSL shader compilation or linking unavailable";
        if(!use_program||!delete_program) goto done;
        program=shader_program(gl);if(!program) {result=2;goto done;}
        use_program(program);if(error()) {result=2;goto done;}
        puts("GL_WORKLOAD SHADERS 257");
    }
    enum { FRAMES=120 }; double durations[FRAMES],total=0;
    for(int i=-4;i<FRAMES;i++) {
        double start=now();
        clear_color(0,0,1,1); clear(0x4000);
        int red=(i%2==0); color(red?1:0,red?0:1,0); begin(4);
        if(shaders) for(int y=0;y<16;y++) for(int x=0;x<16;x++) {
            float left=-0.8f+x*0.1f,bottom=-0.8f+y*0.1f;
            vertex(left,bottom);vertex(left+0.09f,bottom);vertex(left+0.045f,bottom+0.09f);
        }
        vertex(-.75f,-.75f); vertex(.75f,-.75f); vertex(0,.75f); end_draw(); finish();
        double elapsed=now()-start;
        unsigned char center[4]={0}, corner[4]={0};
        read_pixels(256,256,1,1,0x1908,0x1401,center); read_pixels(0,0,1,1,0x1908,0x1401,corner);
        if(error()||(red?(center[0]<250||center[1]>5):(center[1]<250||center[0]>5))||center[2]>5||corner[0]>5||corner[1]>5||corner[2]<250) { result=2; reason="OpenGL draw/readback mismatch"; goto done; }
        if(i>=0) { if(elapsed<=0) {reason="Monotonic timer unavailable";goto done;} durations[i]=elapsed;total+=elapsed; }
    }
    qsort(durations,FRAMES,sizeof(double),compare);
    printf("GL_PROBE PASS %d %.6f %.6f\n",FRAMES,1000*total/FRAMES,1000*durations[113]); result=1;
done:
    if(program) {use_program(0);delete_program(program);}
    if(initialized) { current(display,NULL,NULL,NULL); if(ctx) destroy_context(display,ctx); if(surf) destroy_surface(display,surf); terminate(display); }
    if(gl) dlclose(gl);
    dlclose(lib);
    if(result!=1) printf("GL_PROBE %s %s\n",result==2?"FAIL":"SKIP",reason);
    return result==2?1:0;
}
int main(int argc,char **argv) { if((argc!=2&&argc!=3)||strncmp(argv[1],"/dev/dri/renderD",16)||(argc==3&&strcmp(argv[2],"--shaders"))) return 2; return run(argv[1],argc==3); }
