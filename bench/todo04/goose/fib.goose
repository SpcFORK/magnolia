// fib: naive double recursion (goose port of cpp/fib.cpp). REPS=1
recursive fn fib(n: i64) -> i64 {
    if n < 2 { return n; }
    return fib(n - 1) + fib(n - 2);
}
fn main() {
    let base: i64 = 20;
    var acc: i64 = 0;
    var n: i64 = 0;
    while n < 8 {
        acc += fib(base + n);
        n += 1;
    }
    print("fib=", acc);
}
