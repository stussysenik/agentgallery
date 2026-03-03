#![no_std]

use core::f32::consts::PI;

#[cfg(not(test))]
#[panic_handler]
fn panic(_: &core::panic::PanicInfo) -> ! {
    loop {}
}

#[unsafe(no_mangle)]
pub extern "C" fn sine_wave(out_ptr: *mut f32, count: u32, time: f32, freq: f32, amplitude: f32) {
    unsafe {
        for i in 0..count as usize {
            let t = time + (i as f32) * 0.1;
            let val = amplitude * sin_approx(2.0 * PI * freq * t);
            *out_ptr.add(i) = val;
        }
    }
}

#[unsafe(no_mangle)]
pub extern "C" fn noise_wave(out_ptr: *mut f32, count: u32, time: f32, scale: f32) {
    unsafe {
        for i in 0..count as usize {
            let x = (i as f32) * scale + time;
            *out_ptr.add(i) = value_noise(x);
        }
    }
}

/// Fast sine approximation using Bhaskara I's formula (no libm needed)
fn sin_approx(mut x: f32) -> f32 {
    x = x % (2.0 * PI);
    if x < 0.0 {
        x += 2.0 * PI;
    }
    let sign = if x > PI { -1.0 } else { 1.0 };
    if x > PI {
        x -= PI;
    }
    let num = 16.0 * x * (PI - x);
    let den = 5.0 * PI * PI - 4.0 * x * (PI - x);
    sign * num / den
}

fn floor_f32(x: f32) -> f32 {
    let i = x as i32;
    if (i as f32) > x { (i - 1) as f32 } else { i as f32 }
}

fn value_noise(x: f32) -> f32 {
    let fl = floor_f32(x);
    let xi = fl as i32;
    let xf = x - fl;
    let a = hash_f(xi);
    let b = hash_f(xi + 1);
    let t = xf * xf * (3.0 - 2.0 * xf);
    a + (b - a) * t
}

fn hash_f(n: i32) -> f32 {
    let n = ((n << 13) ^ n) as u32;
    let m = n.wrapping_mul(n.wrapping_mul(n.wrapping_mul(15731).wrapping_add(789221)).wrapping_add(1376312589));
    1.0 - (m & 0x7fffffff) as f32 / 1073741824.0
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_sine_wave_at_zero() {
        let mut buf = [0.0f32; 10];
        sine_wave(buf.as_mut_ptr(), 10, 0.0, 1.0, 1.0);
        assert!(buf[0].abs() < 0.01, "sin(0) should be ~0, got {}", buf[0]);
    }

    #[test]
    fn test_sine_wave_amplitude() {
        let mut buf = [0.0f32; 100];
        sine_wave(buf.as_mut_ptr(), 100, 0.0, 1.0, 2.0);
        for v in buf.iter() {
            assert!(*v <= 2.1 && *v >= -2.1, "value {} exceeds amplitude 2.0", v);
        }
    }

    #[test]
    fn test_noise_range() {
        let mut buf = [0.0f32; 50];
        noise_wave(buf.as_mut_ptr(), 50, 0.0, 0.5);
        for v in buf.iter() {
            assert!(*v >= -1.0 && *v <= 1.0, "noise value {} out of [-1,1]", v);
        }
    }
}
