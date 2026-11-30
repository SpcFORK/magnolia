// particles_soa: homogeneous struct list update (goose port of
// cpp/particles_soa.cpp; struct array inline in one block). REPS=200
struct Particle { x: f64, y: f64, z: f64, vx: f64, vy: f64, vz: f64 }

fn main() {
    let n: i64 = 20000;
    var ps: Particle[>..] = [];
    ps.resize(n, Particle { x: 0, y: 0, z: 0, vx: 0, vy: 0, vz: 0 });
    var i: i64 = 0;
    while i < n {
        ps[i].x = i as f64 * 0.5;
        ps[i].y = (i % 11) as f64 * 0.25;
        ps[i].z = (i % 13) as f64 * 2.0;
        ps[i].vx = (i % 7) as f64 * 1.0;
        ps[i].vy = (i % 5) as f64 * 0.5;
        ps[i].vz = (i % 3) as f64 * 1.5;
        i += 1;
    }
    let dt: f64 = 0.5;
    var acc: i64 = 0;
    var r: i64 = 0;
    while r < 10 {
        i = 0;
        while i < n {
            ps[i].x += ps[i].vx * dt;
            ps[i].y += ps[i].vy * dt;
            ps[i].z += ps[i].vz * dt;
            i += 1;
        }
        if r == 0 || r == 9 {
            var s: i64 = 0;
            i = 0;
            while i < n {
                s += ps[i].x as i64 + ps[i].y as i64 + ps[i].z as i64;
                i += 1;
            }
            acc += s;
        }
        r += 1;
    }
    print("particles=", acc);
}
