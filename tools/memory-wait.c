// Small wait4 supervisor for tools/measure-memory.py. Forking from this
// freshly exec'd process avoids attributing the Python launcher's RSS high
// water mark to the measured child on Linux. No shell is involved.
#define _DEFAULT_SOURCE
#define _DARWIN_C_SOURCE
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/resource.h>
#include <sys/types.h>
#include <sys/wait.h>
#include <unistd.h>

int main(int argc, char **argv) {
    if (argc < 3) return 125;
    char *end = NULL;
    long fd = strtol(argv[1], &end, 10);
    if (*end || fd < 3 || fd > 1048576) return 125;
    pid_t child = fork();
    if (child < 0) { perror("memory supervisor fork"); return 125; }
    if (child == 0) {
        close((int)fd);
        execvp(argv[2], argv + 2);
        perror("memory supervisor exec");
        _exit(127);
    }
    int status;
    struct rusage usage;
    while (wait4(child, &status, 0, &usage) < 0) {
        if (errno == EINTR) continue;
        perror("memory supervisor wait4");
        return 125;
    }
    if (dprintf((int)fd, "%ld\n", usage.ru_maxrss) < 0) {
        perror("memory supervisor report");
        return 125;
    }
    if (WIFEXITED(status)) return WEXITSTATUS(status);
    if (WIFSIGNALED(status)) return 128 + WTERMSIG(status);
    return 125;
}
