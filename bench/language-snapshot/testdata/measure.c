#define _POSIX_C_SOURCE 200809L
#define _DEFAULT_SOURCE
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/resource.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

/* A tiny process forks the actual target. This avoids inheriting the Python
   driver's much larger current RSS into every child's ru_maxrss. */
int main(int argc, char **argv) {
    if (argc < 3) return 125;
    struct timespec begin, end;
    if (clock_gettime(CLOCK_MONOTONIC, &begin)) return 125;
    pid_t pid = fork();
    if (pid == -1) return 125;
    if (pid == 0) { execvp(argv[2], argv + 2); perror("execvp"); _exit(127); }
    int status;
    struct rusage usage;
    while (wait4(pid, &status, 0, &usage) == -1) {
        if (errno != EINTR) return 125;
    }
    if (clock_gettime(CLOCK_MONOTONIC, &end)) return 125;
    FILE *out = fopen(argv[1], "w");
    if (!out) return 125;
    double wall = (end.tv_sec - begin.tv_sec) * 1000.0 + (end.tv_nsec - begin.tv_nsec) / 1000000.0;
    double user = usage.ru_utime.tv_sec * 1000.0 + usage.ru_utime.tv_usec / 1000.0;
    double system = usage.ru_stime.tv_sec * 1000.0 + usage.ru_stime.tv_usec / 1000.0;
    fprintf(out, "{\"wall_ms\":%.6f,\"user_ms\":%.6f,\"system_ms\":%.6f,\"peak_rss_kib\":%ld}\n", wall, user, system, usage.ru_maxrss);
    if (fclose(out)) return 125;
    if (WIFEXITED(status)) return WEXITSTATUS(status);
    if (WIFSIGNALED(status)) return 128 + WTERMSIG(status);
    return 125;
}
