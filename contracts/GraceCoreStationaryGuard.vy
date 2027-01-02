# pragma version 0.4.0

"""
@title GraceCoreStationaryGuard (Vyper 0.4.0)
@notice WAD fixed-point stationary bifurcation & Lyapunov dissipation guard.
Enforces:
- WZ-INIT-001: Starts unlatched (`wall_zero_trapped == False`, `promotion_allowed == False`)
  so valid stationary steps execute, and permanently absorbs into WallZero on any breach.
- Overflow headroom: |xi_wad| <= 10**25 -> xi2 <= 10**32 -> xi4 <= 10**46 ->
  |param_dls * xi4| <= 10**28 * 10**46 = 10**74 < max_value(int256) (~5.7896e76).
- ARITH-ROUND-001: Explicit `_div_trunc_zero` reconciles Vyper's floor-division `//`
  to signed truncation toward zero, matching Solidity `/` bit-for-bit.
"""

WAD: public(constant(int256)) = 10**18
MAX_XI_WAD: public(constant(int256)) = 10**25
MAX_DLS_MAG_WAD: public(constant(int256)) = 10**28

T0_GENESIS_JCS_ROOT: public(constant(bytes32)) = (
    0xd313e38b79bf4ced0d674fe0e516a065dbdb8640e4ee93690d31ffde75bd825c
)


struct BifurcationCert:
    param_a: int256
    param_b: int256
    param_c: int256
    param_dls: int256
    sigma_min: int256
    kappa_g: int256


wall_zero_trapped: public(bool)
promotion_allowed: public(bool)


event WallZeroTripped:
    reason: indexed(String[64])
    timestamp: uint256


event StationaryStepVerified:
    xi_wad: int256
    dissipation_wad: int256


@deploy
def __init__():
    self.wall_zero_trapped = False
    self.promotion_allowed = False


@internal
@pure
def _div_trunc_zero(num: int256, den: int256) -> int256:
    """
    Reconcile Vyper signed floor division (`//`, toward -infinity) to
    truncation toward zero (ARITH-ROUND-001), matching Solidity `/`.
    Safe for |num| <= 10**74 < max_value(int256).
    """
    assert den > 0, "INVALID_DENOMINATOR"
    if num < 0:
        return -((-num) // den)
    return num // den


@internal
def _trap_wall_zero(reason: String[64]) -> bool:
    self.wall_zero_trapped = True
    self.promotion_allowed = False
    log WallZeroTripped(reason=reason, timestamp=block.timestamp)
    return False


@external
def verify_stationary_manifold(cert: BifurcationCert, xi_wad: int256) -> bool:
    assert not self.wall_zero_trapped, "WALL_ZERO_ABSORBING"

    if xi_wad < -MAX_XI_WAD or xi_wad > MAX_XI_WAD:
        return self._trap_wall_zero("XI_OVERFLOW_BOUND_EXCEEDED")

    if (
        cert.param_a != 0
        or cert.param_b != 0
        or cert.param_c != WAD
        or cert.param_dls >= 0
        or cert.param_dls < -MAX_DLS_MAG_WAD
        or cert.sigma_min <= 0
        or cert.kappa_g < WAD
    ):
        return self._trap_wall_zero("BIFURCATION_CONSTRAINT_VIOLATION")

    xi2: int256 = self._div_trunc_zero(xi_wad * xi_wad, WAD)
    xi4: int256 = self._div_trunc_zero(xi2 * xi2, WAD)
    dissipation_wad: int256 = self._div_trunc_zero(cert.param_dls * xi4, WAD)

    if dissipation_wad > 0:
        return self._trap_wall_zero("LYAPUNOV_DISSIPATION_POSITIVE")

    log StationaryStepVerified(xi_wad=xi_wad, dissipation_wad=dissipation_wad)
    return True
