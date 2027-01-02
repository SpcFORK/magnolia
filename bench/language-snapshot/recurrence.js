'use strict';
const n = Number(process.argv[2]);
let x = 1;
for (let i = 0; i < n; i++) x = (x * 17 + 23) % 104729;
console.log(x);
