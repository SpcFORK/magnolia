// sieve: list mutation sweep (goose port of cpp/sieve.cpp, u8 flags). REPS=50
fn main() {
    let n: i64 = 100000;
    var xs: u8[>..] = [];
    xs.resize(n, 1);
    var count: i64 = 0;
    var rep: i64 = 0;
    while rep < 50 {
        var i: i64 = 0;
        while i < n { xs[i] = 1; i += 1; }
        i = 2;
        while i * i < n {
            if xs[i] == 1 {
                var j: i64 = i * i;
                while j < n { xs[j] = 0; j += i; }
            }
            i += 1;
        }
        count = 0;
        var k: i64 = 2;
        while k < n { count += xs[k] as i64; k += 1; }
        rep += 1;
    }
    print("sieve=", count);
}
