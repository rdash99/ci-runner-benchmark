use std::time::Instant;

use rsbench::*;

fn main() {
    let size_mb: usize = std::env::args()
        .nth(1)
        .and_then(|s| s.parse().ok())
        .unwrap_or(32);
    let data = corpus(size_mb << 20, 1, true);
    let mut total = 0.0;
    let mut time = |name: &str, f: &mut dyn FnMut()| {
        let t = Instant::now();
        f();
        let s = t.elapsed().as_secs_f64();
        total += s;
        // Only the corpus operations process size_mb of data.
        if ["deflate", "inflate", "sha256", "crc32"]
            .iter()
            .any(|p| name.starts_with(p))
        {
            println!("{name:<24} {s:8.3}s {:10.1} MiB/s", size_mb as f64 / s);
        } else {
            println!("{name:<24} {s:8.3}s");
        }
    };
    let mut comp = Vec::new();
    time("deflate level 6", &mut || comp = deflate(&data, 6));
    time("inflate", &mut || {
        assert_eq!(inflate(&comp).unwrap().len(), data.len())
    });
    time("sha256", &mut || {
        sha256_hex(&data);
    });
    time("crc32", &mut || {
        crc32(&data);
    });
    time("json encode+decode", &mut || {
        let rs = records(200_000, 7);
        let s = serde_json::to_string(&rs).unwrap();
        let back: Vec<Record> = serde_json::from_str(&s).unwrap();
        assert_eq!(back.len(), rs.len());
    });
    time("prime sieve 3e7", &mut || {
        primes(30_000_000);
    });
    println!("{:<24} {total:8.3}s", "total");
}
