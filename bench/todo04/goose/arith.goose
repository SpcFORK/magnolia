// arith: integer tail-recursive loop (goose port of cpp/arith.cpp). REPS=50
recursive fn go(i: i64, acc: i64) -> i64 {
    if i == 0 { return acc; }
    return go(i - 1, acc + (i * 3) % 1000007);
}
fn main() {
    var acc: i64 = 0;
    var r: i64 = 0;
    while r < 50 {
        acc += go(1000000, 0);
        r += 1;
    }
    print("arith=", acc / 50);
}
