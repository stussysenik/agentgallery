#![no_std]

#[cfg(not(test))]
#[panic_handler]
fn panic(_: &core::panic::PanicInfo) -> ! {
    loop {}
}

use core::f32::consts::PI;

/// Solve one step of a damped harmonic oscillator.
/// Returns packed u64: upper 32 bits = new position (as f32), lower 32 bits = new velocity (as f32).
///
/// Uses the semi-implicit Euler method for stability.
/// frequency: natural frequency in Hz
/// damping: damping ratio (1.0 = critically damped, < 1.0 underdamped, > 1.0 overdamped)
#[unsafe(no_mangle)]
pub extern "C" fn spring_update(
    pos: f32,
    vel: f32,
    target: f32,
    dt: f32,
    frequency: f32,
    damping: f32,
) -> u64 {
    let omega = 2.0 * PI * frequency;
    let displacement = pos - target;

    // Spring force: -omega^2 * displacement
    // Damping force: -2 * damping * omega * velocity
    let accel = -omega * omega * displacement - 2.0 * damping * omega * vel;

    let new_vel = vel + accel * dt;
    let new_pos = pos + new_vel * dt;

    pack_f32_pair(new_pos, new_vel)
}

fn pack_f32_pair(a: f32, b: f32) -> u64 {
    let hi = f32::to_bits(a) as u64;
    let lo = f32::to_bits(b) as u64;
    (hi << 32) | lo
}

#[cfg(test)]
mod tests {
    use super::*;

    fn unpack_f32_pair(packed: u64) -> (f32, f32) {
        let hi = (packed >> 32) as u32;
        let lo = packed as u32;
        (f32::from_bits(hi), f32::from_bits(lo))
    }

    #[test]
    fn test_spring_at_rest() {
        let result = spring_update(1.0, 0.0, 1.0, 0.016, 4.0, 0.5);
        let (pos, vel) = unpack_f32_pair(result);
        assert!((pos - 1.0).abs() < 0.001, "at target pos should stay: {}", pos);
        assert!(vel.abs() < 0.001, "at target vel should be ~0: {}", vel);
    }

    #[test]
    fn test_spring_moves_toward_target() {
        let result = spring_update(0.0, 0.0, 1.0, 0.016, 4.0, 0.5);
        let (pos, _vel) = unpack_f32_pair(result);
        assert!(pos > 0.0, "should move toward target, got {}", pos);
    }

    #[test]
    fn test_spring_converges() {
        let mut pos = 0.0f32;
        let mut vel = 0.0f32;
        let target = 1.0f32;
        for _ in 0..1000 {
            let result = spring_update(pos, vel, target, 0.016, 4.0, 1.0);
            pos = f32::from_bits((result >> 32) as u32);
            vel = f32::from_bits(result as u32);
        }
        assert!((pos - target).abs() < 0.01, "should converge to target, got {}", pos);
    }
}
