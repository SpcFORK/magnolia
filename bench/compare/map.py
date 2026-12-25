N = 200000
m = {}
for i in range(N):
    m["k" + str(i)] = i
total = 0
for i in range(N):
    total += m["k" + str(i)]
for i in range(0, N, 2):
    del m["k" + str(i)]
print(f"{total} {len(m)}")
