/* Export the exact embedded module for offline validation by SPIRV-Tools. */
#define main compute_probe_entry
#include "../compute-probe.c"
#undef main
int main(void) {return fwrite(kernel_il, sizeof(kernel_il[0]), sizeof(kernel_il)/sizeof(kernel_il[0]), stdout)==sizeof(kernel_il)/sizeof(kernel_il[0])?0:1;}
