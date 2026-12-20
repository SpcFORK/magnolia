local N = 200000
local m, n = {}, 0
for i = 0, N - 1 do m["k" .. i] = i end
local total = 0
for i = 0, N - 1 do total = total + m["k" .. i] end
for i = 0, N - 1, 2 do m["k" .. i] = nil end
for _ in pairs(m) do n = n + 1 end
print(total .. " " .. n)
