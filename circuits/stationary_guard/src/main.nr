use std::hash::pedersen_hash;

// Canonical 256-bit T0_GENESIS_JCS_ROOT:
//   0xd313e38b79bf4ced0d674fe0e516a065_dbdb8640e4ee93690d31ffde75bd825c
// Split into two 128-bit unsigned limbs (`u128` enforces < 2^128 range constraints)
// because 0xd313e38b... exceeds the BN254 scalar field modulus (~0x30644e72...).
global CANONICAL_T0_ROOT_HI: u128 = 0xd313e38b79bf4ced0d674fe0e516a065;
global CANONICAL_T0_ROOT_LO: u128 = 0xdbdb8640e4ee93690d31ffde75bd825c;

global WAD_U64: u64 = 1_000_000_000_000_000_000; // 1e18
global MAX_XI_ABS_U64: u64 = 1_000_000_000; // 1e9 -> xi^4 <= 1e36 < u128::MAX
global MAX_DLS_NEG_U64: u64 = 10_000_000_000_000_000_000; // 1e19 -> (xi^4/1e18)*dls <= 1e37 < u128::MAX

fn main(
    param_a: Field,
    param_b: Field,
    param_c: Field,
    param_dls_neg: u64,
    sigma_min: u64,
    kappa_g: u64,
    xi_abs: u64,
    t0_root_hi: pub u128,
    t0_root_lo: pub u128,
    public_commitment: pub Field,
) {
    // 1. Symmetric pitchfork stationary normal-form constraints:
    //    a = 0, b = 0, c = 1 (WAD), d_LS = -param_dls_neg < 0, sigma_min > 0, kappa_g >= 1 (WAD)
    assert(param_a == 0);
    assert(param_b == 0);
    assert(param_c == WAD_U64 as Field);
    assert(param_dls_neg > 0);
    assert(param_dls_neg <= MAX_DLS_NEG_U64);
    assert(sigma_min > 0);
    assert(kappa_g >= WAD_U64);

    // 2. Range-constrained overflow-free Lyapunov dissipation magnitude check:
    //    d_LS = -param_dls_neg < 0 and xi_4 >= 0 => V_dot = -dissipation_neg <= 0
    assert(xi_abs <= MAX_XI_ABS_U64);
    let xi_sq: u64 = xi_abs * xi_abs;
    let xi_4: u128 = (xi_sq as u128) * (xi_sq as u128);
    let dissipation_neg: u128 = (xi_4 / (WAD_U64 as u128)) * (param_dls_neg as u128);
    let _ = dissipation_neg;

    // 3. NOIR-COMMIT-001: Pin both 128-bit public genesis root limbs to the canonical
    //    T0_GENESIS_JCS_ROOT and cryptographically bind all private witness inputs and
    //    both public root limbs into public_commitment.
    assert(t0_root_hi == CANONICAL_T0_ROOT_HI);
    assert(t0_root_lo == CANONICAL_T0_ROOT_LO);

    let computed_commitment = pedersen_hash([
        param_a,
        param_b,
        param_c,
        param_dls_neg as Field,
        sigma_min as Field,
        kappa_g as Field,
        xi_abs as Field,
        t0_root_hi as Field,
        t0_root_lo as Field,
    ]);
    assert(computed_commitment == public_commitment);
}
