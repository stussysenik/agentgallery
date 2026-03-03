#![no_std]

#[cfg(not(test))]
#[panic_handler]
fn panic(_: &core::panic::PanicInfo) -> ! {
    loop {}
}

/// Compute per-character morph between two strings.
/// step: 0.0 = fully source, 1.0 = fully destination
/// Writes intermediate Unicode codepoints to out_ptr.
/// Returns number of codepoints written (= max(src_len, dst_len)).
#[unsafe(no_mangle)]
pub extern "C" fn morph_compute(
    src_ptr: *const u8,
    src_len: u32,
    dst_ptr: *const u8,
    dst_len: u32,
    step: f32,
    out_ptr: *mut u32,
) -> u32 {
    let max_len = if src_len > dst_len { src_len } else { dst_len };
    if max_len == 0 {
        return 0;
    }

    let inv_max = 1.0 / max_len as f32;

    unsafe {
        for i in 0..max_len as usize {
            let threshold = (i as f32) * inv_max;

            let src_char = if i < src_len as usize {
                *src_ptr.add(i) as u32
            } else {
                b' ' as u32
            };

            let dst_char = if i < dst_len as usize {
                *dst_ptr.add(i) as u32
            } else {
                b' ' as u32
            };

            let out_char = if step <= threshold {
                src_char
            } else if step >= threshold + inv_max {
                dst_char
            } else {
                // In transition zone: show block element scramble
                let frac = (step - threshold) * max_len as f32;
                let mix = frac - (frac as i32 as f32);
                if mix < 0.33 {
                    let scramble_base = 0x2591u32;
                    scramble_base + ((i as u32 + (step * 100.0) as u32) % 3)
                } else if mix < 0.66 {
                    dst_char
                } else {
                    src_char
                }
            };

            *out_ptr.add(i) = out_char;
        }
    }

    max_len
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_morph_at_zero() {
        let src = b"Hello";
        let dst = b"World";
        let mut out = [0u32; 5];
        let count = morph_compute(
            src.as_ptr(), 5,
            dst.as_ptr(), 5,
            0.0,
            out.as_mut_ptr(),
        );
        assert_eq!(count, 5);
        assert_eq!(out[0], b'H' as u32);
        assert_eq!(out[4], b'o' as u32);
    }

    #[test]
    fn test_morph_at_one() {
        let src = b"Hello";
        let dst = b"World";
        let mut out = [0u32; 5];
        let count = morph_compute(
            src.as_ptr(), 5,
            dst.as_ptr(), 5,
            1.0,
            out.as_mut_ptr(),
        );
        assert_eq!(count, 5);
        assert_eq!(out[0], b'W' as u32);
        assert_eq!(out[4], b'd' as u32);
    }

    #[test]
    fn test_morph_different_lengths() {
        let src = b"Hi";
        let dst = b"World";
        let mut out = [0u32; 5];
        let count = morph_compute(
            src.as_ptr(), 2,
            dst.as_ptr(), 5,
            1.0,
            out.as_mut_ptr(),
        );
        assert_eq!(count, 5);
        assert_eq!(out[0], b'W' as u32);
    }

    #[test]
    fn test_morph_empty() {
        let mut out = [0u32; 1];
        let count = morph_compute(
            core::ptr::null(), 0,
            core::ptr::null(), 0,
            0.5,
            out.as_mut_ptr(),
        );
        assert_eq!(count, 0);
    }
}
