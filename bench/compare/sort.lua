local xs, s = {}, 42
for i = 1, 200000 do xs[i] = s % 1000000; s = (s * 48271) % 2147483647 end
table.sort(xs)
print(xs[1] + xs[100001] + xs[200000])
