parts = []
for i in range(300000):
    parts.append(str(i) + ",")
print(len("".join(parts)))
