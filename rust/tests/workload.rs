use rsbench::*;

macro_rules! roundtrip_tests {
    ($($name:ident: $len:expr, $seed:expr, $text:expr, $level:expr;)*) => {$(
        #[test]
        fn $name() {
            let data = corpus($len, $seed, $text);
            let c = deflate(&data, $level);
            assert_eq!(inflate(&c).unwrap(), data);
            if $text && $len > 4096 {
                assert!(c.len() < data.len() / 2, "text should compress");
            }
        }
    )*};
}

roundtrip_tests! {
    rt_empty_text_1: 0, 1, true, 1;
    rt_empty_rand_9: 0, 1, false, 9;
    rt_small_text_1: 100, 2, true, 1;
    rt_small_text_6: 100, 2, true, 6;
    rt_small_text_9: 100, 2, true, 9;
    rt_small_rand_6: 100, 3, false, 6;
    rt_4k_text_1: 4096, 4, true, 1;
    rt_4k_text_6: 4096, 4, true, 6;
    rt_4k_text_9: 4096, 4, true, 9;
    rt_4k_rand_1: 4096, 5, false, 1;
    rt_4k_rand_9: 4096, 5, false, 9;
    rt_64k_text_1: 65536, 6, true, 1;
    rt_64k_text_6: 65536, 6, true, 6;
    rt_64k_text_9: 65536, 6, true, 9;
    rt_64k_rand_6: 65536, 7, false, 6;
    rt_1m_text_1: 1 << 20, 8, true, 1;
    rt_1m_text_6: 1 << 20, 8, true, 6;
    rt_1m_text_9: 1 << 20, 8, true, 9;
    rt_1m_rand_1: 1 << 20, 9, false, 1;
    rt_4m_text_6: 4 << 20, 10, true, 6;
}

macro_rules! prime_count_tests {
    ($($name:ident: $n:expr => $count:expr;)*) => {$(
        #[test]
        fn $name() { assert_eq!(primes($n).len(), $count); }
    )*};
}

prime_count_tests! {
    pi_0: 0 => 0;
    pi_1: 1 => 0;
    pi_2: 2 => 1;
    pi_10: 10 => 4;
    pi_100: 100 => 25;
    pi_1000: 1000 => 168;
    pi_10000: 10_000 => 1229;
    pi_100000: 100_000 => 9592;
    pi_1000000: 1_000_000 => 78498;
    pi_10000000: 10_000_000 => 664_579;
}

#[test]
fn sha256_known() {
    assert_eq!(
        sha256_hex(b""),
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    );
    assert_eq!(
        sha256_hex(b"abc"),
        "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
    );
}

#[test]
fn crc32_known() {
    assert_eq!(crc32(b"123456789"), 0xcbf4_3926);
    assert_eq!(crc32(b""), 0);
}

#[test]
fn corpus_is_deterministic() {
    assert_eq!(corpus(10_000, 42, true), corpus(10_000, 42, true));
    assert_ne!(corpus(10_000, 42, true), corpus(10_000, 43, true));
    assert_eq!(corpus(12_345, 1, false).len(), 12_345);
}

#[test]
fn inflate_rejects_garbage() {
    assert!(inflate(&[0xff; 64]).is_err());
}

#[test]
fn records_json_roundtrip() {
    for (n, seed) in [(0, 1), (1, 2), (100, 3), (50_000, 4)] {
        let rs = records(n, seed);
        let s = serde_json::to_string(&rs).unwrap();
        let back: Vec<Record> = serde_json::from_str(&s).unwrap();
        assert_eq!(back, rs);
    }
}

#[test]
fn record_note_is_optional() {
    let r: Record =
        serde_json::from_str(r#"{"id":1,"name":"a","tags":[],"duration_ms":5,"ok":true}"#).unwrap();
    assert_eq!(r.note, None);
    assert!(!serde_json::to_string(&r).unwrap().contains("note"));
}
