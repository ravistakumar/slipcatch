/* Mean and range of a fixed sample. Checked with clang -fsyntax-only; never built. */
#include <stdio.h>
#include <stddef.h>

struct stats {
    double mean;
    int min, max;
};

static struct stats summarise(const int *xs, size_t n) {
    struct stats s = {0.0, xs[0], xs[0]};
    long sum = 0;
    for (size_t i = 0; i < n; i++) {
        sum += xs[i];
        if (xs[i] < s.min) s.min = xs[i];
        if (xs[i] > s.max) s.max = xs[i];
    }
    s.mean = (double)sum / (double)n;
    return s;
}

int main(void) {
    const int sample[] = {4, 8, 15, 16, 23, 42};
    struct stats s = summarise(sample, sizeof sample / sizeof sample[0]);
    printf("mean %.2f, range %d..%d\n", s.mean, s.min, s.max);
    return 0;
}
