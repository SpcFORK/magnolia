import std;
fn main() {
    var xs: i64[>..] = [];
    for i in 20000 { xs.push(i); }
    var total: i64 = 0;
    for rep in 5 {
        let filtered = xs.map() { it * 2 + 1 + rep }.filter() { it % 3 == 0 };
        total += filtered.fold(0) { a, b => a + b };
    }
    print("query=", total);
}
