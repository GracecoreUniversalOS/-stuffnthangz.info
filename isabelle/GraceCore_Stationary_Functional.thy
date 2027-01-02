(* ======================================================================= *)
(* GraceCore Stationary Functional & WallZero Absorbing Guard Proof        *)
(* Imports Main and HOL.Rat, pure ASCII symbols, sorry = 0                 *)
(* ======================================================================= *)
theory GraceCore_Stationary_Functional
  imports Main "HOL.Rat"
begin

section \<open>1. Stationary Bifurcation Certificate & Lyapunov Dissipation\<close>

record bifurcation_cert =
  param_a   :: rat
  param_b   :: rat
  param_c   :: rat
  param_dls :: rat
  sigma_min :: rat
  kappa_g   :: rat

definition lyapunov_dissipation :: "bifurcation_cert \<Rightarrow> rat \<Rightarrow> rat" where
  "lyapunov_dissipation cert xi =
     param_a cert * xi
     + param_b cert * (xi * xi)
     + param_dls cert * ((xi * xi) * (xi * xi))"

definition valid_bifurcation_cert :: "bifurcation_cert \<Rightarrow> bool" where
  "valid_bifurcation_cert cert \<longleftrightarrow>
     param_a cert = 0 \<and>
     param_b cert = 0 \<and>
     param_c cert = 1 \<and>
     param_dls cert < 0 \<and>
     sigma_min cert > 0 \<and>
     kappa_g cert \<ge> 1"

theorem stationary_dissipation_non_positive:
  assumes "valid_bifurcation_cert cert"
  shows "lyapunov_dissipation cert xi \<le> 0"
proof -
  from assms have a0: "param_a cert = 0"
    and b0: "param_b cert = 0"
    and dls_neg: "param_dls cert < 0"
    unfolding valid_bifurcation_cert_def by auto
  have sq_nonneg: "0 \<le> xi * xi"
  proof (cases "0 \<le> xi")
    case True
    from True True show ?thesis by (rule mult_nonneg_nonneg)
  next
    case False
    then have le0: "xi \<le> 0" by simp
    from le0 le0 show ?thesis by (rule mult_nonpos_nonpos)
  qed
  from sq_nonneg sq_nonneg have q4_nonneg: "0 \<le> (xi * xi) * (xi * xi)"
    by (rule mult_nonneg_nonneg)
  from less_imp_le[OF dls_neg] q4_nonneg
  have prod_nonpos: "param_dls cert * ((xi * xi) * (xi * xi)) \<le> 0"
    by (rule mult_nonpos_nonneg)
  show ?thesis
    unfolding lyapunov_dissipation_def
    using a0 b0 prod_nonpos by simp
qed

section \<open>2. Unlatched Genesis & Absorbing WallZero State Machine (WZ-INIT-001)\<close>

record guard_state =
  wall_zero_trapped :: bool
  promotion_allowed :: bool

definition genesis_guard_state :: guard_state where
  "genesis_guard_state = \<lparr> wall_zero_trapped = False, promotion_allowed = False \<rparr>"

definition step_guard :: "guard_state \<Rightarrow> bifurcation_cert \<Rightarrow> rat \<Rightarrow> guard_state" where
  "step_guard s cert xi =
     (if wall_zero_trapped s then s
      else if valid_bifurcation_cert cert \<and> lyapunov_dissipation cert xi \<le> 0 then s
      else \<lparr> wall_zero_trapped = True, promotion_allowed = False \<rparr>)"

lemma genesis_guard_unlatched_and_unpromoted:
  "\<not> wall_zero_trapped genesis_guard_state \<and> \<not> promotion_allowed genesis_guard_state"
  by (simp add: genesis_guard_state_def)

lemma wall_zero_absorbing:
  "wall_zero_trapped s \<Longrightarrow> step_guard s cert xi = s"
  by (simp add: step_guard_def)

lemma valid_step_preserves_unlatched:
  assumes "\<not> wall_zero_trapped s"
    and "valid_bifurcation_cert cert"
  shows "step_guard s cert xi = s"
  using assms stationary_dissipation_non_positive[OF assms(2)]
  by (simp add: step_guard_def)

lemma invalid_cert_latches_wall_zero:
  assumes "\<not> valid_bifurcation_cert cert"
  shows "wall_zero_trapped (step_guard s cert xi)"
  using assms by (simp add: step_guard_def)

lemma promotion_never_enabled:
  assumes "\<not> promotion_allowed s"
  shows "\<not> promotion_allowed (step_guard s cert xi)"
  using assms by (simp add: step_guard_def)

end
