import sys
n = int(sys.argv[1])
x = 1
for _ in range(n):
    x = (x * 17 + 23) % 104729
print(x)
