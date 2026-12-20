const N = 200000
const m = new Map()
for (let i = 0; i < N; i++) m.set("k" + i, i)
let total = 0
for (let i = 0; i < N; i++) total += m.get("k" + i)
for (let i = 0; i < N; i += 2) m.delete("k" + i)
console.log(total + " " + m.size)
