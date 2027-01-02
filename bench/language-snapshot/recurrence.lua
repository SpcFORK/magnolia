local n = tonumber(arg[1])
local x = 1
for i = 1, n do x = (x * 17 + 23) % 104729 end
print(x)
