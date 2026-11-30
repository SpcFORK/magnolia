// records: build/check/throw-away binary trees over an index arena
// (goose port of cpp/records.cpp; goose idiom: grow-only node arena +
// ref params — no per-node allocation, growth preserves references). REPS=50
struct Node { l: i64, r: i64 }

recursive fn make(a: Node[>..]&, next: i64&, d: i64) -> i64 {
    if d == 0 { return -1; }
    let me = next;
    next += 1;
    a.push(Node { l: -1, r: -1 });
    a[me].l = make(a, next, d - 1);
    a[me].r = make(a, next, d - 1);
    return me;
}

recursive fn check(a: Node[:], t: i64) -> i64 {
    if t < 0 { return 1; }
    return 1 + check(a, a[t].l) + check(a, a[t].r);
}

fn main() {
    var arena: Node[>..] = [];
    var next: i64 = 0;
    let longLived = make(arena, next, 12);
    let total = check(arena, longLived);
    var rep: i64 = 0;
    var one: i64 = 0;
    while rep < 50 {
        var acc: i64 = 0;
        var d: i64 = 4;
        while d <= 12 {
            let x = make(arena, next, d);
            let y = make(arena, next, d);
            acc += check(arena, x) + check(arena, y);
            d += 2;
        }
        rep += 1;
    }
    var d2: i64 = 4;
    while d2 <= 12 {
        let x = make(arena, next, d2);
        let y = make(arena, next, d2);
        one += check(arena, x) + check(arena, y);
        d2 += 2;
    }
    print("records=", total + one);
}
