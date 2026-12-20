local parts = {}
for i = 0, 299999 do parts[#parts + 1] = i .. "," end
print(#table.concat(parts))
