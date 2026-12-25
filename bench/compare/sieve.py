N = 2000000
flags = [True] * N
count = 0
for p in range(2, N):
    if flags[p]:
        count += 1
        for j in range(p * p, N, p):
            flags[j] = False
print(count)
