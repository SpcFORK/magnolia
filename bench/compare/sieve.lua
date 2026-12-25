local N = 2000000
local flags = {}
for i = 0, N - 1 do flags[i] = true end
local count = 0
for p = 2, N - 1 do
  if flags[p] then
    count = count + 1
    for j = p * p, N - 1, p do flags[j] = false end
  end
end
print(count)
