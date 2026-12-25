let acc = 0
for (let i = 0; i < 5000000; i++) acc += i * i % 7
console.log(acc)
