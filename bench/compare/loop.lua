local acc = 0
for i = 0, 4999999 do acc = acc + i * i % 7 end
print(acc)
