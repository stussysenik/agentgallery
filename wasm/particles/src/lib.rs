#![no_std]

#[cfg(not(test))]
#[panic_handler]
fn panic(_: &core::panic::PanicInfo) -> ! {
    loop {}
}

/// Update N particles in-place.
/// Buffer layout: [x, y, vx, vy, x, y, vx, vy, ...] (4 f32s per particle)
/// Applies velocity integration, gravity, and boundary bounce.
#[unsafe(no_mangle)]
pub extern "C" fn particles_update(
    ptr: *mut f32,
    count: u32,
    dt: f32,
    gravity: f32,
    width: f32,
    height: f32,
) {
    unsafe {
        for i in 0..count as usize {
            let base = i * 4;
            let x = *ptr.add(base);
            let y = *ptr.add(base + 1);
            let vx = *ptr.add(base + 2);
            let vy = *ptr.add(base + 3);

            // Apply gravity to vertical velocity
            let new_vy = vy + gravity * dt;
            let mut new_x = x + vx * dt;
            let mut new_y = y + new_vy * dt;
            let mut final_vx = vx;
            let mut final_vy = new_vy;

            // Bounce off boundaries
            if new_x < 0.0 {
                new_x = -new_x;
                final_vx = -final_vx * 0.8;
            } else if new_x >= width {
                new_x = 2.0 * width - new_x;
                final_vx = -final_vx * 0.8;
            }

            if new_y < 0.0 {
                new_y = -new_y;
                final_vy = -final_vy * 0.8;
            } else if new_y >= height {
                new_y = 2.0 * height - new_y;
                final_vy = -final_vy * 0.8;
            }

            *ptr.add(base) = new_x;
            *ptr.add(base + 1) = new_y;
            *ptr.add(base + 2) = final_vx;
            *ptr.add(base + 3) = final_vy;
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_particles_no_gravity() {
        // Particle at (5,5) moving right at velocity (10, 0)
        let mut buf = [5.0f32, 5.0, 10.0, 0.0];
        particles_update(buf.as_mut_ptr(), 1, 0.1, 0.0, 100.0, 100.0);
        assert!((buf[0] - 6.0).abs() < 0.01, "x should be 6, got {}", buf[0]);
        assert!((buf[1] - 5.0).abs() < 0.01, "y should be 5, got {}", buf[1]);
    }

    #[test]
    fn test_particles_gravity() {
        let mut buf = [50.0f32, 10.0, 0.0, 0.0];
        particles_update(buf.as_mut_ptr(), 1, 0.1, 9.8, 100.0, 100.0);
        assert!(buf[1] > 10.0, "should fall with gravity, y={}", buf[1]);
    }

    #[test]
    fn test_particles_bounce() {
        // Particle near right edge moving right
        let mut buf = [99.0f32, 50.0, 50.0, 0.0];
        particles_update(buf.as_mut_ptr(), 1, 0.1, 0.0, 100.0, 100.0);
        assert!(buf[2] < 0.0, "vx should be negative after bounce, got {}", buf[2]);
    }

    #[test]
    fn test_multiple_particles() {
        let mut buf = [
            10.0, 10.0, 5.0, 0.0, // particle 0
            20.0, 20.0, -5.0, 0.0, // particle 1
        ];
        particles_update(buf.as_mut_ptr(), 2, 0.1, 0.0, 100.0, 100.0);
        assert!(buf[0] > 10.0, "p0 should move right");
        assert!(buf[4] < 20.0, "p1 should move left");
    }
}
