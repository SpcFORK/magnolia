const N = 2000000
const flags = []
for (let i = 0; i < N; i++) flags.push(true)
let count = 0
for (let p = 2; p < N; p++) {
  if (flags[p]) { count++; for (let j = p * p; j < N; j += p) flags[j] = false }
}
console.log(count)
