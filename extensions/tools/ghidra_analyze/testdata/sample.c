#include <stdio.h>

int secret(int a) { return a * 42 + 7; }

int helper(int a) { return secret(a) - 3; }

int main(int argc, char **argv) {
  puts("https://example.com/api");
  puts("/usr/local/lib/sample");
  return helper(argc);
}
