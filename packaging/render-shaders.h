/* Optional GLSL workload uses the compatibility context already selected by
 * the device-specific EGL probe. Keep the elementary drawing probe separate. */
static U shader_program(void *gl) {
    U (*create_shader)(U)=dlsym(gl,"glCreateShader");
    void (*source)(U,int,const char *const*,const int*)=dlsym(gl,"glShaderSource");
    void (*compile)(U)=dlsym(gl,"glCompileShader");
    void (*shader_iv)(U,U,int*)=dlsym(gl,"glGetShaderiv");
    void (*shader_log)(U,int,int*,char*)=dlsym(gl,"glGetShaderInfoLog");
    void (*delete_shader)(U)=dlsym(gl,"glDeleteShader");
    U (*create_program)(void)=dlsym(gl,"glCreateProgram");
    void (*attach)(U,U)=dlsym(gl,"glAttachShader");
    void (*link)(U)=dlsym(gl,"glLinkProgram");
    void (*program_iv)(U,U,int*)=dlsym(gl,"glGetProgramiv");
    void (*program_log)(U,int,int*,char*)=dlsym(gl,"glGetProgramInfoLog");
    void (*delete_program)(U)=dlsym(gl,"glDeleteProgram");
    if(!create_shader||!source||!compile||!shader_iv||!delete_shader||!create_program||!attach||!link||!program_iv||!delete_program) return 0;
    const char *vertex_source="#version 120\nvarying vec4 tint; void main(){gl_Position=gl_Vertex;tint=gl_Color;}";
    const char *fragment_source="#version 120\nvarying vec4 tint; void main(){float s=0.75+0.25*cos(gl_FragCoord.x*0.025)*cos(gl_FragCoord.y*0.025);gl_FragColor=vec4(tint.rgb*s,1.0);}";
    U shaders[2]={0,0}, program=0; int ok=0;
    for(int i=0;i<2;i++) {
        const char *code=i?fragment_source:vertex_source;
        shaders[i]=create_shader(i?0x8b30:0x8b31);
        if(!shaders[i]) goto done;
        source(shaders[i],1,&code,NULL);compile(shaders[i]);shader_iv(shaders[i],0x8b81,&ok);
        if(!ok) {char log[1024]={0};if(shader_log)shader_log(shaders[i],sizeof(log)-1,NULL,log);fprintf(stderr,"GL shader compile: %s\n",log);goto done;}
    }
    program=create_program(); if(!program) goto done;
    attach(program,shaders[0]);attach(program,shaders[1]);link(program);program_iv(program,0x8b82,&ok);
    if(!ok) {char log[1024]={0};if(program_log)program_log(program,sizeof(log)-1,NULL,log);fprintf(stderr,"GL shader link: %s\n",log);delete_program(program);program=0;}
done:
    for(int i=0;i<2;i++) if(shaders[i]) delete_shader(shaders[i]);
    return program;
}
