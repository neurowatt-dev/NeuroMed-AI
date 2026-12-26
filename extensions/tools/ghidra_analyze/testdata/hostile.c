#include <stdio.h>

#define Z64 "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz"
#define Z640 Z64 Z64 Z64 Z64 Z64 Z64 Z64 Z64 Z64 Z64

int renamed(int a) __asm__("_evil|`name`");

int renamed(int a) { return a + 1; }

int main(int argc, char **argv) {
  puts("cell | break\n```\n# INJECTED HEADING\n```c");
  printf("```\n# INJECTED HEADING\n");
  puts(Z640);
  return renamed(argc);
}
