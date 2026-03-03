#![no_std]

#[cfg(not(test))]
#[panic_handler]
fn panic(_: &core::panic::PanicInfo) -> ! {
    loop {}
}

/// Braille base codepoint U+2800
const BRAILLE_BASE: u32 = 0x2800;

/// Encode 8 dot positions into a braille unicode codepoint.
/// Dots are numbered 1-8 in standard braille order:
///   1 4
///   2 5
///   3 6
///   7 8
/// Input bits: bit 0 = dot 1, bit 1 = dot 2, ... bit 7 = dot 8
#[unsafe(no_mangle)]
pub extern "C" fn braille_encode(dots: u8) -> u32 {
    BRAILLE_BASE + dots as u32
}

/// Render a pixel buffer (1 byte per pixel, 0=off, nonzero=on) into braille codepoints.
/// Each braille character represents a 2x4 pixel block.
/// out_ptr must have room for (width/2) * (height/4) u32 values.
/// Returns the number of codepoints written.
#[unsafe(no_mangle)]
pub extern "C" fn braille_render(
    pixels_ptr: *const u8,
    width: u32,
    height: u32,
    out_ptr: *mut u32,
) -> u32 {
    let cols = width / 2;
    let rows = height / 4;
    let total = cols * rows;

    unsafe {
        for row in 0..rows {
            for col in 0..cols {
                let px = col * 2;
                let py = row * 4;
                let mut dots: u8 = 0;

                // Map pixel positions to braille dot bits
                // Column 0: dots 1,2,3,7 (bits 0,1,2,6)
                // Column 1: dots 4,5,6,8 (bits 3,4,5,7)
                let dot_map: [(u32, u32, u8); 8] = [
                    (px, py,     0), // dot 1
                    (px, py + 1, 1), // dot 2
                    (px, py + 2, 2), // dot 3
                    (px + 1, py,     3), // dot 4
                    (px + 1, py + 1, 4), // dot 5
                    (px + 1, py + 2, 5), // dot 6
                    (px, py + 3, 6), // dot 7
                    (px + 1, py + 3, 7), // dot 8
                ];

                for &(x, y, bit) in &dot_map {
                    if x < width && y < height {
                        let idx = (y * width + x) as usize;
                        if *pixels_ptr.add(idx) != 0 {
                            dots |= 1 << bit;
                        }
                    }
                }

                let out_idx = (row * cols + col) as usize;
                *out_ptr.add(out_idx) = BRAILLE_BASE + dots as u32;
            }
        }
    }

    total
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_braille_encode_empty() {
        assert_eq!(braille_encode(0), 0x2800); // empty braille
    }

    #[test]
    fn test_braille_encode_full() {
        assert_eq!(braille_encode(0xFF), 0x28FF); // all dots
    }

    #[test]
    fn test_braille_encode_dot1() {
        assert_eq!(braille_encode(0x01), 0x2801); // just dot 1
    }

    #[test]
    fn test_braille_render_empty() {
        let pixels = [0u8; 4 * 8]; // 4 wide, 8 tall = 2 cols x 2 rows of braille
        let mut out = [0u32; 4];
        let count = braille_render(pixels.as_ptr(), 4, 8, out.as_mut_ptr());
        assert_eq!(count, 4);
        for cp in &out {
            assert_eq!(*cp, 0x2800);
        }
    }

    #[test]
    fn test_braille_render_full() {
        let pixels = [1u8; 2 * 4]; // 2 wide, 4 tall = 1 braille char
        let mut out = [0u32; 1];
        let count = braille_render(pixels.as_ptr(), 2, 4, out.as_mut_ptr());
        assert_eq!(count, 1);
        assert_eq!(out[0], 0x28FF);
    }
}
