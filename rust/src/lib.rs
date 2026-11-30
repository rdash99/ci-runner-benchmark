//! A small workload: a deterministic corpus generator, deflate round trips,
//! hashing, and a JSON record codec.

use std::io::{Read, Write};

use flate2::{read::DeflateDecoder, write::DeflateEncoder, Compression};
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};

/// xorshift64* PRNG, deterministic for a seed.
pub struct Rng(u64);

impl Rng {
    pub fn new(seed: u64) -> Self {
        Rng(seed.wrapping_mul(0x9e37_79b9_7f4a_7c15) | 1)
    }
    pub fn next_u64(&mut self) -> u64 {
        let mut x = self.0;
        x ^= x >> 12;
        x ^= x << 25;
        x ^= x >> 27;
        self.0 = x;
        x.wrapping_mul(0x2545_f491_4f6c_dd1d)
    }
    pub fn below(&mut self, n: u64) -> u64 {
        self.next_u64() % n
    }
}

const WORDS: &[&str] = &[
    "the",
    "of",
    "and",
    "to",
    "in",
    "is",
    "was",
    "for",
    "on",
    "that",
    "with",
    "build",
    "cache",
    "runner",
    "network",
    "test",
    "module",
    "package",
    "compile",
    "link",
    "archive",
    "source",
    "binary",
    "release",
    "state",
    "national",
    "known",
    "university",
    "city",
    "world",
];

/// Text-like bytes (compressible) or random bytes (incompressible).
pub fn corpus(len: usize, seed: u64, text: bool) -> Vec<u8> {
    let mut r = Rng::new(seed);
    let mut out = Vec::with_capacity(len);
    while out.len() < len {
        if text {
            out.extend_from_slice(WORDS[r.below(WORDS.len() as u64) as usize].as_bytes());
            out.push(if r.below(12) == 0 { b'\n' } else { b' ' });
        } else {
            out.extend_from_slice(&r.next_u64().to_le_bytes());
        }
    }
    out.truncate(len);
    out
}

pub fn deflate(data: &[u8], level: u32) -> Vec<u8> {
    let mut enc = DeflateEncoder::new(Vec::new(), Compression::new(level));
    enc.write_all(data).expect("in-memory write");
    enc.finish().expect("in-memory finish")
}

pub fn inflate(data: &[u8]) -> std::io::Result<Vec<u8>> {
    let mut out = Vec::new();
    DeflateDecoder::new(data).read_to_end(&mut out)?;
    Ok(out)
}

pub fn sha256_hex(data: &[u8]) -> String {
    Sha256::digest(data)
        .iter()
        .map(|b| format!("{b:02x}"))
        .collect()
}

pub fn crc32(data: &[u8]) -> u32 {
    crc32fast::hash(data)
}

/// A build record, as a CI system might store one.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Record {
    pub id: u64,
    pub name: String,
    pub tags: Vec<String>,
    pub duration_ms: u64,
    pub ok: bool,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub note: Option<String>,
}

pub fn records(n: usize, seed: u64) -> Vec<Record> {
    let mut r = Rng::new(seed);
    (0..n)
        .map(|i| Record {
            id: i as u64,
            name: format!("job-{}", WORDS[r.below(WORDS.len() as u64) as usize]),
            tags: (0..r.below(4)).map(|t| format!("t{t}")).collect(),
            duration_ms: r.below(600_000),
            ok: r.below(10) != 0,
            note: if r.below(3) == 0 {
                Some("retried".into())
            } else {
                None
            },
        })
        .collect()
}

/// Sieve of Eratosthenes.
pub fn primes(n: usize) -> Vec<usize> {
    if n < 2 {
        return Vec::new();
    }
    let mut composite = vec![false; n + 1];
    let mut out = Vec::new();
    for i in 2..=n {
        if composite[i] {
            continue;
        }
        out.push(i);
        let mut j = i * i;
        while j <= n {
            composite[j] = true;
            j += i;
        }
    }
    out
}
