#![no_std]

#[cfg(not(test))]
#[panic_handler]
fn panic(_: &core::panic::PanicInfo) -> ! {
    loop {}
}

/// Hex cube coordinate distance.
/// Uses axial coordinates (q, r), with s derived as s = -q - r.
#[unsafe(no_mangle)]
pub extern "C" fn hex_distance(q1: i32, r1: i32, q2: i32, r2: i32) -> i32 {
    let dq = (q1 - q2).abs();
    let dr = (r1 - r2).abs();
    let ds = ((q1 + r1) - (q2 + r2)).abs();
    // In cube coordinates, distance = max(|dq|, |dr|, |ds|)
    max3(dq, dr, ds)
}

fn max3(a: i32, b: i32, c: i32) -> i32 {
    let m = if a > b { a } else { b };
    if m > c { m } else { c }
}

/// Get all hex cells in a ring at given radius from center.
/// Writes (q, r) pairs to out_ptr. Returns number of cells written.
/// A ring at radius R has 6*R cells (except radius 0 which has 1).
#[unsafe(no_mangle)]
pub extern "C" fn hex_ring(
    center_q: i32,
    center_r: i32,
    radius: i32,
    out_ptr: *mut i32,
) -> u32 {
    if radius == 0 {
        unsafe {
            *out_ptr = center_q;
            *out_ptr.add(1) = center_r;
        }
        return 1;
    }

    // Six hex directions in axial coordinates
    let directions: [(i32, i32); 6] = [
        (1, 0), (0, 1), (-1, 1), (-1, 0), (0, -1), (1, -1),
    ];

    // Start at the "top" of the ring
    let mut q = center_q + radius * directions[4].0;
    let mut r = center_r + radius * directions[4].1;

    let mut idx = 0u32;
    unsafe {
        for dir in &directions {
            for _ in 0..radius {
                *out_ptr.add((idx * 2) as usize) = q;
                *out_ptr.add((idx * 2 + 1) as usize) = r;
                idx += 1;
                q += dir.0;
                r += dir.1;
            }
        }
    }

    idx
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_hex_distance_same() {
        assert_eq!(hex_distance(0, 0, 0, 0), 0);
    }

    #[test]
    fn test_hex_distance_adjacent() {
        assert_eq!(hex_distance(0, 0, 1, 0), 1);
        assert_eq!(hex_distance(0, 0, 0, 1), 1);
        assert_eq!(hex_distance(0, 0, -1, 1), 1);
    }

    #[test]
    fn test_hex_distance_two() {
        assert_eq!(hex_distance(0, 0, 2, 0), 2);
    }

    #[test]
    fn test_hex_ring_zero() {
        let mut out = [0i32; 2];
        let count = hex_ring(0, 0, 0, out.as_mut_ptr());
        assert_eq!(count, 1);
        assert_eq!(out[0], 0);
        assert_eq!(out[1], 0);
    }

    #[test]
    fn test_hex_ring_one() {
        let mut out = [0i32; 12]; // 6 cells * 2 coords
        let count = hex_ring(0, 0, 1, out.as_mut_ptr());
        assert_eq!(count, 6);
        // All cells should be at distance 1 from center
        for i in 0..6 {
            let q = out[i * 2];
            let r = out[i * 2 + 1];
            assert_eq!(hex_distance(0, 0, q, r), 1, "cell ({},{}) not at distance 1", q, r);
        }
    }

    #[test]
    fn test_hex_ring_two() {
        let mut out = [0i32; 24]; // 12 cells * 2 coords
        let count = hex_ring(0, 0, 2, out.as_mut_ptr());
        assert_eq!(count, 12);
    }
}
