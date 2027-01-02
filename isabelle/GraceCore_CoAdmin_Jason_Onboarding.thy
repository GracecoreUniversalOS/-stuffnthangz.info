(* ========================================================================= *)
(* GraceCore Sequence #041: Co-Admin #2 Jason Allen Perry Onboarding Theory  *)
(* Pure ASCII Isabelle2026 specification (sorry = 0, oops = 0, oracle = 0,   *)
(* axiomatization = 0). Formalizes dual-physical quorum onboarding and       *)
(* fail-closed WallZero absorption on proof debt or unilateral escalation.   *)
(* ========================================================================= *)
theory GraceCore_CoAdmin_Jason_Onboarding
  imports Main
begin

definition COADMIN1_EMAIL :: string where
  "COADMIN1_EMAIL = ''ansunperrycomm@gmail.com''"

definition COADMIN1_HANDLE :: string where
  "COADMIN1_HANDLE = ''ansun.perry@stuffnthangz.go''"

definition COADMIN2_EMAIL :: string where
  "COADMIN2_EMAIL = ''jasonallenperry@gmail.com''"

definition COADMIN2_HANDLE :: string where
  "COADMIN2_HANDLE = ''jason.perry@stuffnthangz.go''"

definition ARCHITECT_HANDLE :: string where
  "ARCHITECT_HANDLE = ''SHIVA_0x186''"

definition COADMIN2_ROLE :: string where
  "COADMIN2_ROLE = ''ROLE_COADMIN_PHYSICAL_2''"

definition PREV_SEQ_HEAD :: string where
  "PREV_SEQ_HEAD = ''94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18''"

definition MASTER_PCR0_HEX :: string where
  "MASTER_PCR0_HEX = ''2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6''"

definition T0_GENESIS_JCS_SHA256 :: string where
  "T0_GENESIS_JCS_SHA256 = ''d313e38b79bf4ced0d674fe0e516a065dbdb8640e4ee93690d31ffde75bd825c''"

definition WALL_ZERO_EXIT_CODE :: nat where
  "WALL_ZERO_EXIT_CODE = 79"

record coadmin_onboarding_state =
  coadmin1_shiva_anchored :: bool
  coadmin2_jason_registered :: bool
  dual_physical_quorum_active :: bool
  sorry_count :: nat
  oops_count :: nat
  oracle_count :: nat
  axiomatization_count :: nat
  wall_zero_trapped :: bool
  promotion_allowed :: bool

definition zero_proof_debt :: "coadmin_onboarding_state \<Rightarrow> bool" where
  "zero_proof_debt s \<longleftrightarrow>
     sorry_count s = 0 \<and>
     oops_count s = 0 \<and>
     oracle_count s = 0 \<and>
     axiomatization_count s = 0"

definition validate_coadmin_onboarding :: "coadmin_onboarding_state \<Rightarrow> bool" where
  "validate_coadmin_onboarding s \<longleftrightarrow>
     coadmin1_shiva_anchored s \<and>
     coadmin2_jason_registered s \<and>
     dual_physical_quorum_active s \<and>
     zero_proof_debt s \<and>
     \<not> wall_zero_trapped s \<and>
     \<not> promotion_allowed s"

definition coadmin_quorum_step :: "coadmin_onboarding_state \<Rightarrow> bool \<Rightarrow> coadmin_onboarding_state" where
  "coadmin_quorum_step s req_promote =
     (if wall_zero_trapped s \<or> req_promote \<or> \<not> validate_coadmin_onboarding s
      then s \<lparr> wall_zero_trapped := True, promotion_allowed := False \<rparr>
      else s)"

lemma coadmin_principals_distinct:
  "COADMIN1_EMAIL \<noteq> COADMIN2_EMAIL"
  by (simp add: COADMIN1_EMAIL_def COADMIN2_EMAIL_def)

theorem coadmin_onboarding_zero_proof_debt:
  assumes "coadmin1_shiva_anchored s"
      and "coadmin2_jason_registered s"
      and "dual_physical_quorum_active s"
      and "sorry_count s = 0"
      and "oops_count s = 0"
      and "oracle_count s = 0"
      and "axiomatization_count s = 0"
      and "\<not> wall_zero_trapped s"
      and "\<not> promotion_allowed s"
  shows "validate_coadmin_onboarding s"
  using assms
  unfolding validate_coadmin_onboarding_def zero_proof_debt_def
  by simp

theorem coadmin_quorum_rejects_proof_debt:
  assumes "sorry_count s > 0 \<or> oops_count s > 0 \<or> oracle_count s > 0 \<or> axiomatization_count s > 0"
  shows "\<not> validate_coadmin_onboarding s"
  using assms
  unfolding validate_coadmin_onboarding_def zero_proof_debt_def
  by auto

theorem coadmin_quorum_requires_both_principals:
  assumes "\<not> coadmin1_shiva_anchored s \<or> \<not> coadmin2_jason_registered s"
  shows "\<not> validate_coadmin_onboarding s"
  using assms
  unfolding validate_coadmin_onboarding_def
  by auto

theorem coadmin_quorum_fail_closed_absorbing:
  assumes "wall_zero_trapped s \<or> req_promote \<or> \<not> validate_coadmin_onboarding s"
  shows "wall_zero_trapped (coadmin_quorum_step s req_promote) \<and>
         \<not> promotion_allowed (coadmin_quorum_step s req_promote)"
  using assms
  unfolding coadmin_quorum_step_def
  by simp

end
