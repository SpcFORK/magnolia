// stride_jit: runtime-parameterized stride/divisor/threshold kernel; params
// derive from loaded data (goose port of cpp/stride_jit.cpp). REPS=200
fn kernel(x: i64, s: i64, d: i64, t: i64) -> i64 {
    return ((x * d + ((x >> s) & 1) * t) & 65535) % 251;
}

fn main() {
    let n: i64 = 20000;
    var xs: i64[>..] = [];
    xs.resize(n, 0);
    var i: i64 = 0;
    while i < n {
        xs[i] = ((i + 1) * 7919) % 1000003;
        i += 1;
    }
    let s = (xs[1] % 5) + 2;
    let d = (xs[2] % 7) + 3;
    let t = (xs[3] % 997) + 1;
    var acc: i64 = 0;
    var r: i64 = 0;
    while r < 50 {
        i = 0;
        while i < n {
            acc += kernel(xs[i], s, d, t);
            i += 1;
        }
        r += 1;
    }
    print("stride=", acc);
}
