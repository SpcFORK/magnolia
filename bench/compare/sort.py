xs, s = [], 42
for i in range(200000):
    xs.append(s % 1000000)
    s = (s * 48271) % 2147483647
xs.sort()
print(xs[0] + xs[100000] + xs[199999])
