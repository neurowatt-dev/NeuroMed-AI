# Ghidra Report: sample.bin

## Overview

| Field | Value |
| --- | --- |
| File | /tmp/sample.bin |
| Format | Mac OS X Mach-O |
| Language | AARCH64:LE:64:AppleSilicon |
| Processor | AARCH64 64-bit little-endian |
| Compiler | unknown |
| Image base | 100000000 |
| Address range | 100000000 - 10000bfff |
| MD5 | f257d7443f6568a8f99fedf5e34a83b2 |
| SHA-256 | 5c52ef8874d71d487fb737d7347811a50a8d3c5c5aa613019482757d2e3e901a |
| Functions | 4 |
| Imports | 1 |
| Exports / entry points | 4 |
| Defined strings | 32 |

## Sections

| Name | Start | End | Size | Perm | Initialized |
| --- | --- | --- | --- | --- | --- |
| __TEXT | 100000000 | 10000045f | 1120 | r-x | yes |
| __text | 100000460 | 1000004eb | 140 | r-x | yes |
| __stubs | 1000004ec | 1000004f7 | 12 | r-x | yes |
| __cstring | 1000004f8 | 100000527 | 48 | r-- | yes |
| __unwind_info | 100000528 | 100003fff | 15064 | r-- | yes |
| __got | 100004000 | 100004007 | 8 | rw- | yes |
| __DATA_CONST | 100004008 | 100007fff | 16376 | rw- | yes |
| __LINKEDIT | 100008000 | 1000082d7 | 728 | r-- | yes |
| __LINKEDIT | 1000082d8 | 10000bfff | 15656 | r-- | no |

## Imports

1 symbols from 1 libraries.

| Library | Symbol |
| --- | --- |
| /usr/lib/libSystem.B.dylib | _puts |

## Exports / Entry Points

4 entries.

| Name | Address |
| --- | --- |
| entry | 1000004a8 |
| __mh_execute_header | 100000000 |
| _helper | 100000480 |
| _secret | 100000460 |

## Strings

32 defined strings (30 collected).

### URLs

| Address | Value |
| --- | --- |
| 1000004f8 | https://example.com/api |

### Paths

| Address | Value |
| --- | --- |
| 100000364 | /usr/lib/dyld |
| 1000003f0 | /usr/lib/libSystem.B.dylib |
| 100000510 | /usr/local/lib/sample |

### Other (longest first)

| Address | Value |
| --- | --- |
| 10000810a | __mh_execute_header |
| 10000807e | _mh_execute_header |
| 1000001a0 | __unwind_info |
| 1000001f8 | __DATA_CONST |
| 100000248 | __DATA_CONST |
| 100000028 | __PAGEZERO |
| 100000290 | __LINKEDIT |
| 1000081ac | sample.bin |
| 100000150 | __cstring |
| 100000100 | __stubs |
| 10000811e | _helper |
| 10000812c | _secret |
| 100000070 | __TEXT |
| 1000000b0 | __text |
| 1000000c0 | __TEXT |
| 100000110 | __TEXT |
| 100000160 | __TEXT |
| 1000001b0 | __TEXT |
| 100008092 | helper |
| 1000080a0 | secret |
| 100000238 | __got |
| 100008055 | _puts |
| 100008126 | _main |
| 100008134 | _puts |
| 10000809a | main |
| 100008062 | _ |

## Functions

4 functions (1 thunks).

### Largest

| Name | Address | Size | Callers | Callees |
| --- | --- | --- | --- | --- |
| entry | 1000004a8 | 68 | 0 | 2 |
| _helper | 100000480 | 40 | 1 | 1 |
| _secret | 100000460 | 32 | 1 | 0 |

### Most called

| Name | Address | Callers | Size |
| --- | --- | --- | --- |
| _secret | 100000460 | 1 | 32 |
| _helper | 100000480 | 1 | 40 |
| entry | 1000004a8 | 0 | 68 |

## Decompiled Functions

### entry @ 1000004a8

```c
void entry(undefined4 param_1)

{
  _puts("https://example.com/api");
  _puts("/usr/local/lib/sample");
  _helper(param_1);
  return;
}
```

### _helper @ 100000480

```c
int _helper(undefined4 param_1)

{
  int iVar1;
  
  iVar1 = _secret(param_1);
  return iVar1 + -3;
}
```

### _secret @ 100000460

```c
int _secret(int param_1)

{
  return param_1 * 0x2a + 7;
}
```
