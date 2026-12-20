const xs = []
let s = 42
for (let i = 0; i < 200000; i++) { xs.push(s % 1000000); s = (s * 48271) % 2147483647 }
xs.sort((a, b) => a - b)
console.log(xs[0] + xs[100000] + xs[199999])
