#include <cstdio>
#include <vector>
int main() {
    std::vector<long long> xs;
    for (long long i = 0; i < 20000; ++i) xs.push_back(i);
    long long total = 0;
    for (long long rep = 0; rep < 5; ++rep) {
        std::vector<long long> snapshot(xs), projected;
        for (auto x : snapshot) {
            auto v = x * 2 + 1 + rep;
            if (v % 3 == 0) projected.push_back(v);
        }
        std::vector<long long> fold_snapshot(projected);
        long long sum = 0;
        for (auto x : fold_snapshot) sum += x;
        total += sum;
    }
    std::printf("query=%lld\n", total);
}
