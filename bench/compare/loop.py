acc = 0
for i in range(5000000):
    acc += i * i % 7
print(acc)
