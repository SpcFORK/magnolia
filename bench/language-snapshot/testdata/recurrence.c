#include <stdio.h>
#include <stdlib.h>
int main(int argc, char **argv) {
    if (argc != 2) return 2;
    long n = strtol(argv[1], 0, 10), x = 1;
    for (long i = 0; i < n; i++) x = (x * 17 + 23) % 104729;
    printf("%ld\n", x);
    return 0;
}
