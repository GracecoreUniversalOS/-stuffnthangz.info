// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

/// @title GraceCoreStationaryGuard
/// @notice WAD fixed-point stationary bifurcation & Lyapunov dissipation guard.
/// Enforces:
/// - WZ-INIT-001: Starts unlatched (`wallZeroTrapped == false`, `promotionAllowed == false`)
///   so valid stationary steps execute, and permanently absorbs into WallZero on any breach.
/// - Overflow headroom: |xiWad| <= 1e25 -> xi2 <= 1e32 -> xi4 <= 1e46 ->
///   |paramDls * xi4| <= 1e28 * 1e46 = 1e74 < type(int256).max (~5.7896e76).
/// - ARITH-ROUND-001: Explicit signed truncation toward zero matching Vyper `_div_trunc_zero`.
contract GraceCoreStationaryGuard {
    int256 public constant WAD = 1e18;
    int256 public constant MAX_XI_WAD = 1e25;
    int256 public constant MAX_DLS_MAG_WAD = 1e28;

    bytes32 public constant T0_GENESIS_JCS_ROOT =
        0xd313e38b79bf4ced0d674fe0e516a065dbdb8640e4ee93690d31ffde75bd825c;

    bool public wallZeroTrapped = false;
    bool public promotionAllowed = false;

    struct BifurcationCert {
        int256 paramA;
        int256 paramB;
        int256 paramC;
        int256 paramDls;
        int256 sigmaMin;
        int256 kappaG;
    }

    event WallZeroTripped(bytes32 indexed reason, uint256 timestamp);
    event StationaryStepVerified(int256 xiWad, int256 dissipationWad);

    error WallZeroAbsorbingState();
    error InvalidDenominator();

    /// @dev Signed division truncating toward zero (identical to Solidity `/` for den > 0
    /// and matched bit-for-bit by Vyper `_div_trunc_zero` under ARITH-ROUND-001).
    function _divTruncZero(int256 num, int256 den) internal pure returns (int256) {
        if (den <= 0) revert InvalidDenominator();
        return num / den;
    }

    function _trapWallZero(bytes32 reason) internal returns (bool) {
        wallZeroTrapped = true;
        promotionAllowed = false;
        emit WallZeroTripped(reason, block.timestamp);
        return false;
    }

    function verifyAndStep(
        BifurcationCert calldata cert,
        int256 xiWad
    ) external returns (bool) {
        if (wallZeroTrapped) revert WallZeroAbsorbingState();

        if (xiWad < -MAX_XI_WAD || xiWad > MAX_XI_WAD) {
            return _trapWallZero("XI_OVERFLOW_BOUND_EXCEEDED");
        }

        if (
            cert.paramA != 0 ||
            cert.paramB != 0 ||
            cert.paramC != WAD ||
            cert.paramDls >= 0 ||
            cert.paramDls < -MAX_DLS_MAG_WAD ||
            cert.sigmaMin <= 0 ||
            cert.kappaG < WAD
        ) {
            return _trapWallZero("BIFURCATION_CONSTRAINT_VIOLATION");
        }

        int256 xi2 = _divTruncZero(xiWad * xiWad, WAD);
        int256 xi4 = _divTruncZero(xi2 * xi2, WAD);
        int256 dissipationWad = _divTruncZero(cert.paramDls * xi4, WAD);

        if (dissipationWad > 0) {
            return _trapWallZero("LYAPUNOV_DISSIPATION_POSITIVE");
        }

        emit StationaryStepVerified(xiWad, dissipationWad);
        return true;
    }
}
