// computefuse: fused map-square + reduce-sum over 20k ints
// (goose port of cpp/computefuse.cpp; one pass, no intermediate). REPS=50
fn main() {
    let n: i64 = 20000;
    var total: i64 = 0;
    var rep: i64 = 0;
    while rep < 50 {
        var sse: i64 = 0;
        var i: i64 = 1;
        while i <= n { sse += i * i; i += 1; }
        total += sse % 7;
        rep += 1;
    }
    print("computefuse=", total);
}
