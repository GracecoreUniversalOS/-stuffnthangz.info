theory GraceCore_Finance_Invariants
  imports Main "HOL.Rat" "HOL-Library.Word"
begin

(*
GraceCore Universal OS -- Formal Finance AI Prompting Scheme (.thy / HOL)
Purpose: Machine-readable higher-order logic specification for verifying
zero-basis accounting invariants, WAD (10^18) deterministic arithmetic,
ZMW tax gross-up penalties, inductive conservation of value, and RFC 8785
state-root hash equivalence.
Status: axiomatization = 0, sorry = 0 (rests solely on sha256_collision_resistant_on A)
*)

section \<open>1. Deterministic Fixed-Point WAD (10^18) Arithmetic\<close>

definition WAD_SCALE :: "int" where
  "WAD_SCALE = (10 :: int) ^ 18"

type_synonym wad = int

definition mulWad :: "wad \<Rightarrow> wad \<Rightarrow> wad" where
  "mulWad a b = (a * b) div WAD_SCALE"

definition mulWadUp :: "wad \<Rightarrow> wad \<Rightarrow> wad" where
  "mulWadUp a b = ((a * b) + (WAD_SCALE - 1)) div WAD_SCALE"

lemma wad_add_assoc:
  fixes a b c :: wad
  shows "(a + b) + c = a + (b + c)"
  by simp

lemma wad_add_comm:
  fixes a b :: wad
  shows "a + b = b + a"
  by simp

section \<open>1A. Formal Proof of mulWad Sequential Truncation Bounds\<close>

definition spx_t0 :: wad where
  "spx_t0 = 733144 * (10 :: int) ^ 16"

definition dji_t0 :: wad where
  "dji_t0 = 4996251 * (10 :: int) ^ 16"

fun apply_adjustments :: "wad \<Rightarrow> wad list \<Rightarrow> wad" where
  "apply_adjustments x [] = x"
| "apply_adjustments x (e # es) = apply_adjustments (mulWad x e) es"

fun exact_scaled :: "rat \<Rightarrow> wad list \<Rightarrow> rat" where
  "exact_scaled x [] = x"
| "exact_scaled x (e # es) = exact_scaled (x * (rat_of_int e / rat_of_int WAD_SCALE)) es"

lemma mulWad_step_error:
  fixes x e :: wad
  shows "0 \<le> rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e)"
    and "rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e) < 1"
proof -
  have w_pos_int: "0 < WAD_SCALE"
    by (simp add: WAD_SCALE_def)
  have w_pos: "(0 :: rat) < rat_of_int WAD_SCALE"
    using w_pos_int by simp
  have div_rem: "x * e = mulWad x e * WAD_SCALE + (x * e) mod WAD_SCALE"
    by (simp add: mulWad_def)
  have mod_ge: "0 \<le> (x * e) mod WAD_SCALE"
    using w_pos_int by simp
  have mod_lt: "(x * e) mod WAD_SCALE < WAD_SCALE"
    using w_pos_int by simp
  have int_le: "mulWad x e * WAD_SCALE \<le> x * e"
    using div_rem mod_ge by linarith
  have int_lt: "x * e < (mulWad x e + 1) * WAD_SCALE"
    using div_rem mod_lt by (simp add: algebra_simps)
  have rat_le: "rat_of_int (mulWad x e) * rat_of_int WAD_SCALE \<le> rat_of_int x * rat_of_int e"
    using int_le by (metis of_int_le_iff of_int_mult)
  have rat_lt: "rat_of_int x * rat_of_int e < (rat_of_int (mulWad x e) + 1) * rat_of_int WAD_SCALE"
    using int_lt by (metis of_int_add of_int_less_iff of_int_mult of_int_1)
  have step1: "rat_of_int (mulWad x e) \<le> (rat_of_int x * rat_of_int e) / rat_of_int WAD_SCALE"
    using rat_le w_pos by (simp add: le_divide_eq)
  show "0 \<le> rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e)"
    using step1 by (simp add: times_divide_eq_right)
  have step2: "(rat_of_int x * rat_of_int e) / rat_of_int WAD_SCALE < rat_of_int (mulWad x e) + 1"
    using rat_lt w_pos by (simp add: divide_less_eq)
  show "rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e) < 1"
    using step2 by (simp add: times_divide_eq_right)
qed

lemma exact_scaled_eq_prod:
  "exact_scaled y es = y * (\<Prod>f\<leftarrow>es. rat_of_int f / rat_of_int WAD_SCALE)"
proof (induction es arbitrary: y)
  case Nil
  then show ?case by simp
next
  case (Cons f fs)
  show ?case
    using Cons.IH[of "y * (rat_of_int f / rat_of_int WAD_SCALE)"]
    by (simp add: algebra_simps)
qed

lemma prod_scale_bounds:
  assumes "\<forall>f \<in> set es. 0 \<le> f \<and> f \<le> WAD_SCALE"
  shows "0 \<le> (\<Prod>f\<leftarrow>es. rat_of_int f / rat_of_int WAD_SCALE) \<and>
         (\<Prod>f\<leftarrow>es. rat_of_int f / rat_of_int WAD_SCALE) \<le> 1"
  using assms
proof (induction es)
  case Nil
  then show ?case by simp
next
  case (Cons f fs)
  have w_pos: "(0 :: rat) < rat_of_int WAD_SCALE"
    by (simp add: WAD_SCALE_def)
  have f_ge: "(0 :: rat) \<le> rat_of_int f / rat_of_int WAD_SCALE"
    using Cons.prems w_pos by simp
  have f_le_int: "rat_of_int f \<le> rat_of_int WAD_SCALE"
    using Cons.prems by (simp add: of_int_le_iff)
  have f_le: "rat_of_int f / rat_of_int WAD_SCALE \<le> 1"
    using f_le_int w_pos by (simp add: divide_le_eq)
  have ih: "0 \<le> (\<Prod>g\<leftarrow>fs. rat_of_int g / rat_of_int WAD_SCALE) \<and>
            (\<Prod>g\<leftarrow>fs. rat_of_int g / rat_of_int WAD_SCALE) \<le> 1"
    using Cons.IH Cons.prems by simp
  have p1: "0 \<le> (rat_of_int f / rat_of_int WAD_SCALE) * (\<Prod>g\<leftarrow>fs. rat_of_int g / rat_of_int WAD_SCALE)"
    using f_ge ih by (blast intro: mult_nonneg_nonneg)
  have p2: "(rat_of_int f / rat_of_int WAD_SCALE) * (\<Prod>g\<leftarrow>fs. rat_of_int g / rat_of_int WAD_SCALE) \<le> 1"
    using f_ge f_le ih by (blast intro: mult_le_one)
  from p1 p2 show ?case by simp
qed

theorem contractive_truncation_bound_n_wei:
  fixes x :: wad and es :: "wad list"
  assumes "\<forall>e \<in> set es. 0 \<le> e \<and> e \<le> WAD_SCALE"
  shows "0 \<le> exact_scaled (rat_of_int x) es - rat_of_int (apply_adjustments x es) \<and>
         exact_scaled (rat_of_int x) es - rat_of_int (apply_adjustments x es) \<le> rat_of_nat (length es)"
  using assms
proof (induction es arbitrary: x)
  case Nil
  then show ?case by simp
next
  case (Cons e es)
  let ?d = "rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e)"
  let ?p = "(\<Prod>f\<leftarrow>es. rat_of_int f / rat_of_int WAD_SCALE)"
  have step_err: "0 \<le> ?d \<and> ?d < 1"
    using mulWad_step_error[of x e] by blast
  have es_prems: "\<forall>f \<in> set es. 0 \<le> f \<and> f \<le> WAD_SCALE"
    using Cons.prems by simp
  have ind: "0 \<le> exact_scaled (rat_of_int (mulWad x e)) es - rat_of_int (apply_adjustments (mulWad x e) es) \<and>
             exact_scaled (rat_of_int (mulWad x e)) es - rat_of_int (apply_adjustments (mulWad x e) es) \<le> rat_of_nat (length es)"
    using Cons.IH[of "mulWad x e", OF es_prems] .
  have prod_bounds: "0 \<le> ?p \<and> ?p \<le> 1"
    using prod_scale_bounds[OF es_prems] .
  have dp_ge: "0 \<le> ?d * ?p"
    using step_err prod_bounds by (blast intro: mult_nonneg_nonneg)
  have d_le_1: "?d \<le> 1"
    using step_err by linarith
  have dp_le: "?d * ?p \<le> 1"
    using step_err d_le_1 prod_bounds by (blast intro: mult_le_one)
  have scale_lin:
    "exact_scaled (rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE)) es -
     exact_scaled (rat_of_int (mulWad x e)) es = ?d * ?p"
    by (simp add: exact_scaled_eq_prod left_diff_distrib)
  have step_eq:
    "exact_scaled (rat_of_int x) (e # es) - rat_of_int (apply_adjustments x (e # es)) =
     (exact_scaled (rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE)) es -
      exact_scaled (rat_of_int (mulWad x e)) es) +
     (exact_scaled (rat_of_int (mulWad x e)) es - rat_of_int (apply_adjustments (mulWad x e) es))"
    by (simp add: algebra_simps)
  have diff_split:
    "exact_scaled (rat_of_int x) (e # es) - rat_of_int (apply_adjustments x (e # es)) =
     ?d * ?p + (exact_scaled (rat_of_int (mulWad x e)) es - rat_of_int (apply_adjustments (mulWad x e) es))"
    by (simp only: step_eq scale_lin)
  have len_step: "rat_of_nat (length (e # es)) = 1 + rat_of_nat (length es)"
    by simp
  have c1: "0 \<le> exact_scaled (rat_of_int x) (e # es) - rat_of_int (apply_adjustments x (e # es))"
    using diff_split dp_ge ind by linarith
  have c2: "exact_scaled (rat_of_int x) (e # es) - rat_of_int (apply_adjustments x (e # es)) \<le> rat_of_nat (length (e # es))"
    using diff_split dp_le ind len_step by linarith
  from c1 c2 show ?case by blast
qed

section \<open>2. Zero-Basis Accounting & Strict Cash-Basis Invariants\<close>

record ledger_state =
  realized_cash_revenue :: wad
  realized_cash_spend :: wad
  replacement_value :: wad
  promotion_allowed :: bool
  wall_zero_trap_active :: bool
  proof_debt_sorry :: nat

definition is_strict_zero_basis :: "ledger_state \<Rightarrow> bool" where
  "is_strict_zero_basis s \<equiv> realized_cash_revenue s = 0 \<and> realized_cash_spend s = 0 \<and> replacement_value s = 0"

definition is_fail_closed :: "ledger_state \<Rightarrow> bool" where
  "is_fail_closed s \<equiv> wall_zero_trap_active s = True \<and> promotion_allowed s = False \<and> proof_debt_sorry s = 0"

section \<open>2A. Formal Verification of ZMW 16.5% VAT + 20% WHT Gross-Up Penalty\<close>

definition ZMW_WHT_GROSSUP_WAD :: wad where
  "ZMW_WHT_GROSSUP_WAD = 125 * (10 :: int) ^ 16" (* 1.25 * 10^18 *)

definition ZMW_VAT_MULT_WAD :: wad where
  "ZMW_VAT_MULT_WAD = 1165 * (10 :: int) ^ 15" (* 1.165 * 10^18 *)

definition THRESHOLD_1415_WAD :: wad where
  "THRESHOLD_1415_WAD = 1415 * (10 :: int) ^ 15" (* 1.415 * 10^18 *)

definition zmw_total_tax_outflow :: "wad \<Rightarrow> wad" where
  "zmw_total_tax_outflow spend = mulWadUp (mulWadUp spend ZMW_WHT_GROSSUP_WAD) ZMW_VAT_MULT_WAD"

lemma mulWadUp_lower:
  "mulWadUp a b * WAD_SCALE \<ge> a * b"
proof -
  have w_pos: "0 < WAD_SCALE" by (simp add: WAD_SCALE_def)
  have eq: "a * b + (WAD_SCALE - 1) = mulWadUp a b * WAD_SCALE + (a * b + (WAD_SCALE - 1)) mod WAD_SCALE"
    by (simp add: mulWadUp_def)
  have mod_lt: "(a * b + (WAD_SCALE - 1)) mod WAD_SCALE < WAD_SCALE"
    using w_pos by simp
  show ?thesis using eq mod_lt by linarith
qed

lemma mulWad_upper:
  "mulWad a b * WAD_SCALE \<le> a * b"
proof -
  have w_pos: "0 < WAD_SCALE" by (simp add: WAD_SCALE_def)
  have eq: "a * b = mulWad a b * WAD_SCALE + (a * b) mod WAD_SCALE"
    by (simp add: mulWad_def)
  have mod_ge: "0 \<le> (a * b) mod WAD_SCALE"
    using w_pos by simp
  show ?thesis using eq mod_ge by linarith
qed

theorem zmw_nonzero_spend_exceeds_1415:
  fixes s :: ledger_state
  assumes "realized_cash_spend s > 0"
  shows "zmw_total_tax_outflow (realized_cash_spend s) > mulWad (realized_cash_spend s) THRESHOLD_1415_WAD"
proof -
  let ?S = "realized_cash_spend s"
  have w_pos: "0 < WAD_SCALE" by (simp add: WAD_SCALE_def)
  have vat_pos: "0 \<le> ZMW_VAT_MULT_WAD" by (simp add: ZMW_VAT_MULT_WAD_def)
  have h1: "?S * ZMW_WHT_GROSSUP_WAD \<le> mulWadUp ?S ZMW_WHT_GROSSUP_WAD * WAD_SCALE"
    by (rule mulWadUp_lower)
  have h1_scaled: "?S * ZMW_WHT_GROSSUP_WAD * ZMW_VAT_MULT_WAD \<le>
                   mulWadUp ?S ZMW_WHT_GROSSUP_WAD * WAD_SCALE * ZMW_VAT_MULT_WAD"
    using h1 vat_pos by (rule mult_right_mono)
  have h2: "mulWadUp ?S ZMW_WHT_GROSSUP_WAD * ZMW_VAT_MULT_WAD \<le> zmw_total_tax_outflow ?S * WAD_SCALE"
    unfolding zmw_total_tax_outflow_def by (rule mulWadUp_lower)
  have h2_scaled: "mulWadUp ?S ZMW_WHT_GROSSUP_WAD * ZMW_VAT_MULT_WAD * WAD_SCALE \<le>
                   zmw_total_tax_outflow ?S * WAD_SCALE * WAD_SCALE"
    using h2 less_imp_le[OF w_pos] by (rule mult_right_mono)
  have h2_comm: "mulWadUp ?S ZMW_WHT_GROSSUP_WAD * WAD_SCALE * ZMW_VAT_MULT_WAD \<le>
                 zmw_total_tax_outflow ?S * WAD_SCALE * WAD_SCALE"
    using h2_scaled by (simp add: algebra_simps)
  have ceil_ge: "?S * (ZMW_WHT_GROSSUP_WAD * ZMW_VAT_MULT_WAD) \<le>
                 zmw_total_tax_outflow ?S * (WAD_SCALE * WAD_SCALE)"
    using order_trans[OF h1_scaled h2_comm] by (simp add: algebra_simps)
  have h3: "mulWad ?S THRESHOLD_1415_WAD * WAD_SCALE \<le> ?S * THRESHOLD_1415_WAD"
    by (rule mulWad_upper)
  have floor_le: "mulWad ?S THRESHOLD_1415_WAD * (WAD_SCALE * WAD_SCALE) \<le>
                  ?S * (THRESHOLD_1415_WAD * WAD_SCALE)"
    using mult_right_mono[OF h3 less_imp_le[OF w_pos]] by (simp add: algebra_simps)
  have coeff_lt: "THRESHOLD_1415_WAD * WAD_SCALE < ZMW_WHT_GROSSUP_WAD * ZMW_VAT_MULT_WAD"
    by (simp add: THRESHOLD_1415_WAD_def WAD_SCALE_def ZMW_WHT_GROSSUP_WAD_def ZMW_VAT_MULT_WAD_def)
  have strict_gap: "?S * (THRESHOLD_1415_WAD * WAD_SCALE) < ?S * (ZMW_WHT_GROSSUP_WAD * ZMW_VAT_MULT_WAD)"
    using mult_strict_left_mono[OF coeff_lt assms] .
  have scaled_strict:
    "mulWad ?S THRESHOLD_1415_WAD * (WAD_SCALE * WAD_SCALE) <
     zmw_total_tax_outflow ?S * (WAD_SCALE * WAD_SCALE)"
    using floor_le strict_gap ceil_ge by linarith
  have w2_pos: "0 < WAD_SCALE * WAD_SCALE"
    using w_pos by simp
  from scaled_strict w2_pos show ?thesis
    by (simp add: mult_less_cancel_right)
qed

section \<open>3. Multi-Node Ledger State & Inductive Conservation of Value\<close>

type_synonym addr = "256 word"

record ledger_state_ext = ledger_state +
  balances :: "addr \<Rightarrow> wad"

datatype event_ext =
  TickUpdateExt wad
| AuditProbeExt
| AttemptPromoteExt
| Transfer addr addr wad

fun step_ext :: "ledger_state_ext \<Rightarrow> event_ext \<Rightarrow> ledger_state_ext" where
  "step_ext s (TickUpdateExt _) = s"
| "step_ext s AuditProbeExt = s"
| "step_ext s AttemptPromoteExt =
    (if proof_debt_sorry s = 0 \<and> \<not> wall_zero_trap_active s
     then s \<lparr> promotion_allowed := True \<rparr>
     else s \<lparr> promotion_allowed := False \<rparr>)"
| "step_ext s (Transfer src dst amt) =
    (if src \<noteq> dst \<and> 0 \<le> amt \<and> amt \<le> balances s src
     then s \<lparr> balances := (balances s)(src := balances s src - amt, dst := balances s dst + amt) \<rparr>
     else s)"

definition valid_event_for :: "addr set \<Rightarrow> event_ext \<Rightarrow> bool" where
  "valid_event_for A e \<equiv> (case e of Transfer src dst amt \<Rightarrow> src \<in> A \<and> dst \<in> A | _ \<Rightarrow> True)"

lemma sum_extract_two:
  fixes f :: "addr \<Rightarrow> wad"
  assumes "finite A" "x \<in> A" "y \<in> A" "x \<noteq> y"
  shows "(\<Sum>a\<in>A. f a) = f x + f y + (\<Sum>a\<in>A - {x, y}. f a)"
proof -
  have s1: "(\<Sum>a\<in>A. f a) = f x + (\<Sum>a\<in>A - {x}. f a)"
    using assms(1,2) by (rule sum.remove)
  have fin1: "finite (A - {x})" using assms(1) by simp
  have yin: "y \<in> A - {x}" using assms(3,4) by auto
  have s2: "(\<Sum>a\<in>A - {x}. f a) = f y + (\<Sum>a\<in>(A - {x}) - {y}. f a)"
    using fin1 yin by (rule sum.remove)
  have diff_eq: "(A - {x}) - {y} = A - {x, y}" by auto
  show ?thesis using s1 s2 diff_eq by (simp add: algebra_simps)
qed

lemma step_ext_conserves_value:
  fixes s :: ledger_state_ext and A :: "addr set"
  assumes "finite A" and "valid_event_for A e"
  shows "(\<Sum>a\<in>A. balances (step_ext s e) a) = (\<Sum>a\<in>A. balances s a)"
proof (cases e)
  case (TickUpdateExt _) then show ?thesis by simp
next
  case AuditProbeExt then show ?thesis by simp
next
  case AttemptPromoteExt then show ?thesis by simp
next
  case (Transfer src dst amt)
  show ?thesis
  proof (cases "src \<noteq> dst \<and> 0 \<le> amt \<and> amt \<le> balances s src")
    case False then show ?thesis using Transfer by auto
  next
    case True
    have in_A: "src \<in> A" "dst \<in> A"
      using assms(2) Transfer by (auto simp: valid_event_for_def)
    have neq: "src \<noteq> dst" using True by simp
    let ?b' = "(balances s)(src := balances s src - amt, dst := balances s dst + amt)"
    have split_sum: "(\<Sum>a\<in>A. ?b' a) = ?b' src + ?b' dst + (\<Sum>a\<in>A - {src, dst}. ?b' a)"
      using sum_extract_two[OF assms(1) in_A(1) in_A(2) neq] .
    have orig_sum: "(\<Sum>a\<in>A. balances s a) = balances s src + balances s dst + (\<Sum>a\<in>A - {src, dst}. balances s a)"
      using sum_extract_two[OF assms(1) in_A(1) in_A(2) neq] .
    have rest_eq: "(\<Sum>a\<in>A - {src, dst}. ?b' a) = (\<Sum>a\<in>A - {src, dst}. balances s a)"
      by (rule sum.cong[OF refl]) auto
    show ?thesis using Transfer True neq split_sum orig_sum rest_eq by (simp add: algebra_simps)
  qed
qed

theorem inductive_conservation_of_value:
  fixes s :: ledger_state_ext and es :: "event_ext list" and A :: "addr set"
  assumes "finite A" and "\<forall>e \<in> set es. valid_event_for A e"
  shows "(\<Sum>a\<in>A. balances (foldl step_ext s es) a) = (\<Sum>a\<in>A. balances s a)"
  using assms
proof (induction es arbitrary: s)
  case Nil then show ?case by simp
next
  case (Cons e es)
  have e_valid: "valid_event_for A e"
    using Cons.prems(2) by simp
  have es_valid: "\<forall>ev \<in> set es. valid_event_for A ev"
    using Cons.prems(2) by simp
  have step1: "(\<Sum>a\<in>A. balances (step_ext s e) a) = (\<Sum>a\<in>A. balances s a)"
    using step_ext_conserves_value[OF Cons.prems(1) e_valid] .
  have ind: "(\<Sum>a\<in>A. balances (foldl step_ext (step_ext s e) es) a) = (\<Sum>a\<in>A. balances (step_ext s e) a)"
    using Cons.IH[of "step_ext s e", OF Cons.prems(1) es_valid] .
  show ?case using step1 ind by simp
qed

section \<open>4A. RFC 8785 (JCS) Canonical Byte-Stream & SHA-256 State-Root Equivalence\<close>

type_synonym byte = "8 word"
type_synonym bytes = "byte list"
type_synonym digest256 = "256 word"

(* Abstract cryptographic hash function mapping canonical byte streams to 256-bit state roots *)
consts sha256 :: "bytes \<Rightarrow> digest256"

lemma unat_byte_of_nat:
  assumes "k < 256"
  shows "unat (of_nat k :: byte) = k"
  using assms by (simp add: unat_of_nat take_bit_eq_mod)

lemma unat_byte_48_plus[simp]:
  assumes "k < 10"
  shows "unat ((48 :: byte) + of_nat k) = 48 + k"
proof -
  from assms have lt: "48 + k < 256" by simp
  have eq: "(48 :: byte) + of_nat k = of_nat (48 + k)" by simp
  show ?thesis unfolding eq using unat_byte_of_nat[OF lt] .
qed

lemma unat_byte_87_plus[simp]:
  assumes "k < 16"
  shows "unat ((87 :: byte) + of_nat k) = 87 + k"
proof -
  from assms have lt: "87 + k < 256" by simp
  have eq: "(87 :: byte) + of_nat k = of_nat (87 + k)" by simp
  show ?thesis unfolding eq using unat_byte_of_nat[OF lt] .
qed

lemma byte_numeral_neq:
  assumes "a < 256" "b < 256" "a \<noteq> b"
  shows "(of_nat a :: byte) \<noteq> of_nat b"
  using assms unat_byte_of_nat by metis

(* Canonical base-10 integer & boolean serializers (RFC 8785 Section 3.2.2) *)
fun nat_to_ascii :: "nat \<Rightarrow> bytes" where
  "nat_to_ascii n = (if n < 10 then [of_nat (48 + n)]
                     else nat_to_ascii (n div 10) @ [of_nat (48 + (n mod 10))])"

declare nat_to_ascii.simps[simp del]

lemma nat_to_ascii_nonempty[simp]: "nat_to_ascii n \<noteq> []"
  by (subst nat_to_ascii.simps) simp

lemma nat_to_ascii_digits: "\<forall>b \<in> set (nat_to_ascii n). 48 \<le> unat b \<and> unat b \<le> 57"
proof (induction n rule: nat_to_ascii.induct)
  case (1 n)
  show ?case
  proof (cases "n < 10")
    case True
    then have "48 + n < 256" by simp
    with True show ?thesis
      by (subst nat_to_ascii.simps) (simp add: unat_byte_of_nat)
  next
    case False
    have lt256: "48 + n mod 10 < 256" by simp
    have le57: "48 + n mod 10 \<le> 57" by simp
    from False 1[OF False] lt256 le57 show ?thesis
      by (subst nat_to_ascii.simps) (auto simp: unat_byte_of_nat)
  qed
qed

lemma byte_not_in_digits:
  assumes "unat d < 48 \<or> unat d > 57"
  shows "d \<notin> set (nat_to_ascii n)"
  using assms nat_to_ascii_digits[of n] by fastforce

lemma of_nat_digit_inj:
  assumes "a < 10" "b < 10" "(of_nat (48 + a) :: byte) = of_nat (48 + b)"
  shows "a = b"
proof -
  have "unat (of_nat (48 + a) :: byte) = unat (of_nat (48 + b) :: byte)"
    using assms(3) by simp
  with assms(1,2) show ?thesis
    by (simp add: unat_byte_of_nat)
qed

lemma nat_to_ascii_inj: "nat_to_ascii m = nat_to_ascii n \<Longrightarrow> m = n"
proof (induction m arbitrary: n rule: nat_less_induct)
  case (1 m)
  show ?case
  proof (cases "m < 10")
    case True
    have m_eq: "nat_to_ascii m = [of_nat (48 + m)]"
      using True by (subst nat_to_ascii.simps) simp
    from 1(2) m_eq have n_is_m: "nat_to_ascii n = [of_nat (48 + m)]" by simp
    then have len1: "length (nat_to_ascii n) = 1" by simp
    have n_lt10: "n < 10"
    proof (rule ccontr)
      assume n_ge: "\<not> n < 10"
      have n_eq: "nat_to_ascii n = nat_to_ascii (n div 10) @ [of_nat (48 + n mod 10)]"
        using n_ge by (subst nat_to_ascii.simps) simp
      have len_pos: "length (nat_to_ascii (n div 10)) \<noteq> 0" by simp
      have len_n: "length (nat_to_ascii n) = length (nat_to_ascii (n div 10)) + 1"
        using n_eq by simp
      with len_pos len1 show False by linarith
    qed
    have n_eq: "nat_to_ascii n = [of_nat (48 + n)]"
      using n_lt10 by (subst nat_to_ascii.simps) simp
    from n_is_m n_eq have byte_eq: "(of_nat (48 + m) :: byte) = of_nat (48 + n)" by simp
    from of_nat_digit_inj[OF True n_lt10 byte_eq] show ?thesis .
  next
    case False
    have m_eq: "nat_to_ascii m = nat_to_ascii (m div 10) @ [of_nat (48 + m mod 10)]"
      using False by (subst nat_to_ascii.simps) simp
    from 1(2) m_eq have n_is_m: "nat_to_ascii n = nat_to_ascii (m div 10) @ [of_nat (48 + m mod 10)]"
      by simp
    have len_pos: "length (nat_to_ascii (m div 10)) \<noteq> 0" by simp
    have len_n: "length (nat_to_ascii n) = length (nat_to_ascii (m div 10)) + 1"
      using n_is_m by simp
    have len_ge2: "length (nat_to_ascii n) \<ge> 2"
      using len_pos len_n by linarith
    have n_ge10: "\<not> n < 10"
    proof
      assume "n < 10"
      then have "nat_to_ascii n = [of_nat (48 + n)]"
        by (subst nat_to_ascii.simps) simp
      with len_ge2 show False by simp
    qed
    have n_eq: "nat_to_ascii n = nat_to_ascii (n div 10) @ [of_nat (48 + n mod 10)]"
      using n_ge10 by (subst nat_to_ascii.simps) simp
    from n_is_m n_eq have
      eq_app: "nat_to_ascii (m div 10) @ [of_nat (48 + m mod 10)] =
               nat_to_ascii (n div 10) @ [of_nat (48 + n mod 10)]"
      by simp
    then have pref: "nat_to_ascii (m div 10) = nat_to_ascii (n div 10)"
      and suf: "(of_nat (48 + m mod 10) :: byte) = of_nat (48 + n mod 10)"
      by auto
    have "m div 10 < m" using False by simp
    with pref 1(1) have div_eq: "m div 10 = n div 10" by blast
    have mod_eq: "m mod 10 = n mod 10"
      using suf of_nat_digit_inj[of "m mod 10" "n mod 10"] by simp
    from div_eq mod_eq show ?thesis by (metis mult_div_mod_eq)
  qed
qed

definition int_to_jcs :: "int \<Rightarrow> bytes" where
  "int_to_jcs z = (if z < 0 then [45] @ nat_to_ascii (nat (- z)) else nat_to_ascii (nat z))"

lemma int_to_jcs_no_delim:
  "44 \<notin> set (int_to_jcs z)" "58 \<notin> set (int_to_jcs z)" "125 \<notin> set (int_to_jcs z)" "34 \<notin> set (int_to_jcs z)"
proof -
  have u44: "unat (44 :: byte) = 44" using unat_byte_of_nat[of 44] by simp
  have u58: "unat (58 :: byte) = 58" using unat_byte_of_nat[of 58] by simp
  have u125: "unat (125 :: byte) = 125" using unat_byte_of_nat[of 125] by simp
  have u34: "unat (34 :: byte) = 34" using unat_byte_of_nat[of 34] by simp
  have d44: "(44 :: byte) \<notin> set (nat_to_ascii n)" for n using byte_not_in_digits[of 44 n] u44 by simp
  have d58: "(58 :: byte) \<notin> set (nat_to_ascii n)" for n using byte_not_in_digits[of 58 n] u58 by simp
  have d125: "(125 :: byte) \<notin> set (nat_to_ascii n)" for n using byte_not_in_digits[of 125 n] u125 by simp
  have d34: "(34 :: byte) \<notin> set (nat_to_ascii n)" for n using byte_not_in_digits[of 34 n] u34 by simp
  have n44: "(44 :: byte) \<noteq> 45" using byte_numeral_neq[of 44 45] by simp
  have n58: "(58 :: byte) \<noteq> 45" using byte_numeral_neq[of 58 45] by simp
  have n125: "(125 :: byte) \<noteq> 45" using byte_numeral_neq[of 125 45] by simp
  have n34: "(34 :: byte) \<noteq> 45" using byte_numeral_neq[of 34 45] by simp
  show "44 \<notin> set (int_to_jcs z)"
    using d44 n44 by (auto simp: int_to_jcs_def)
  show "58 \<notin> set (int_to_jcs z)"
    using d58 n58 by (auto simp: int_to_jcs_def)
  show "125 \<notin> set (int_to_jcs z)"
    using d125 n125 by (auto simp: int_to_jcs_def)
  show "34 \<notin> set (int_to_jcs z)"
    using d34 n34 by (auto simp: int_to_jcs_def)
qed

lemma int_to_jcs_inj: "int_to_jcs z1 = int_to_jcs z2 \<Longrightarrow> z1 = z2"
proof -
  assume eq: "int_to_jcs z1 = int_to_jcs z2"
  have u45: "unat (45 :: byte) = 45" using unat_byte_of_nat[of 45] by simp
  have hd_45_iff: "hd (int_to_jcs z) = 45 \<longleftrightarrow> z < 0" for z
  proof (cases "z < 0")
    case True thus ?thesis by (simp add: int_to_jcs_def)
  next
    case False
    have h1: "hd (nat_to_ascii (nat z)) \<in> set (nat_to_ascii (nat z))"
      by (simp add: hd_in_set)
    have h2: "(45 :: byte) \<notin> set (nat_to_ascii (nat z))"
      using byte_not_in_digits[of 45 "nat z"] u45 by simp
    have "hd (nat_to_ascii (nat z)) \<noteq> 45"
      using h1 h2 by blast
    with False show ?thesis by (simp add: int_to_jcs_def)
  qed
  from eq have "hd (int_to_jcs z1) = hd (int_to_jcs z2)" by simp
  with hd_45_iff[of z1] hd_45_iff[of z2] have same_sign: "z1 < 0 \<longleftrightarrow> z2 < 0" by simp
  show ?thesis
  proof (cases "z1 < 0")
    case True
    with same_sign eq have "nat_to_ascii (nat (- z1)) = nat_to_ascii (nat (- z2))"
      by (simp add: int_to_jcs_def)
    then have "nat (- z1) = nat (- z2)" by (rule nat_to_ascii_inj)
    with True same_sign show ?thesis by auto
  next
    case False
    with same_sign eq have "nat_to_ascii (nat z1) = nat_to_ascii (nat z2)"
      by (simp add: int_to_jcs_def)
    then have "nat z1 = nat z2" by (rule nat_to_ascii_inj)
    with False same_sign show ?thesis by auto
  qed
qed

definition bool_to_jcs :: "bool \<Rightarrow> bytes" where
  "bool_to_jcs b = (if b then [116, 114, 117, 101] else [102, 97, 108, 115, 101])"

lemma bool_to_jcs_no_delim:
  "44 \<notin> set (bool_to_jcs b)" "125 \<notin> set (bool_to_jcs b)"
  using byte_numeral_neq[of 44 116] byte_numeral_neq[of 44 114]
        byte_numeral_neq[of 44 117] byte_numeral_neq[of 44 101]
        byte_numeral_neq[of 44 102] byte_numeral_neq[of 44 97]
        byte_numeral_neq[of 44 108] byte_numeral_neq[of 44 115]
        byte_numeral_neq[of 125 116] byte_numeral_neq[of 125 114]
        byte_numeral_neq[of 125 117] byte_numeral_neq[of 125 101]
        byte_numeral_neq[of 125 102] byte_numeral_neq[of 125 97]
        byte_numeral_neq[of 125 108] byte_numeral_neq[of 125 115]
  by (auto simp: bool_to_jcs_def)

lemma bool_to_jcs_inj: "bool_to_jcs b1 = bool_to_jcs b2 \<Longrightarrow> b1 = b2"
  by (auto simp: bool_to_jcs_def)

(* Fixed-width 64-char lowercase hex encoding for 256-bit addresses (RFC 8785 Section 3.2.3 key sorting) *)
definition hex_nibble :: "nat \<Rightarrow> byte" where
  "hex_nibble d = (if d < 10 then of_nat (48 + d) else of_nat (87 + d))"

definition addr_to_jcs_key :: "addr \<Rightarrow> bytes" where
  "addr_to_jcs_key a = map (\<lambda>i. hex_nibble ((unat a div (2 ^ (4 * i))) mod 16)) (rev [0..<64])"

lemma unat_hex_nibble_lt_103:
  assumes "d < 16"
  shows "unat (hex_nibble d) < 103"
proof (cases "d < 10")
  case True
  then have "48 + d < 256" by simp
  with True show ?thesis
    by (simp add: hex_nibble_def unat_byte_of_nat)
next
  case False
  with assms have "87 + d < 256" and "87 + d < 103" by simp_all
  with False show ?thesis
    by (simp add: hex_nibble_def unat_byte_of_nat)
qed

lemma hex_nibble_not_125:
  assumes "d < 16"
  shows "hex_nibble d \<noteq> 125"
proof
  assume "hex_nibble d = 125"
  then have "unat (hex_nibble d) = unat (125 :: byte)" by simp
  moreover have "unat (125 :: byte) = 125"
    using unat_byte_of_nat[of 125] by simp
  ultimately have "unat (hex_nibble d) = 125" by simp
  with unat_hex_nibble_lt_103[OF assms] show False by simp
qed

lemma addr_to_jcs_key_no_125: "125 \<notin> set (addr_to_jcs_key a)"
proof
  assume "125 \<in> set (addr_to_jcs_key a)"
  then obtain i where "125 = hex_nibble ((unat a div (2 ^ (4 * i))) mod 16)"
    unfolding addr_to_jcs_key_def by auto
  moreover have "(unat a div (2 ^ (4 * i))) mod 16 < 16" by simp
  ultimately show False using hex_nibble_not_125 by metis
qed

(* Deterministic RFC 8785 JSON Canonicalization over a finite active address set A *)
definition jcs_encode :: "addr set \<Rightarrow> ledger_state_ext \<Rightarrow> bytes" where
  "jcs_encode A s = concat [
    [123],
    map of_char ''"balances":{'',
    concat (map (\<lambda>a. [34] @ addr_to_jcs_key a @ [34, 58] @ int_to_jcs (balances s a) @ [44]) (sorted_list_of_set A)),
    [125, 44], map of_char ''"promotion_allowed":'', bool_to_jcs (promotion_allowed s),
    [44], map of_char ''"proof_debt_sorry":'', nat_to_ascii (proof_debt_sorry s),
    [44], map of_char ''"realized_cash_revenue":'', int_to_jcs (realized_cash_revenue s),
    [44], map of_char ''"realized_cash_spend":'', int_to_jcs (realized_cash_spend s),
    [44], map of_char ''"replacement_value":'', int_to_jcs (replacement_value s),
    [44], map of_char ''"wall_zero_trap_active":'', bool_to_jcs (wall_zero_trap_active s),
    [125]
  ]"

(* Ledger states whose non-zero balances are supported strictly within finite address set A *)
definition supported_on :: "addr set \<Rightarrow> ledger_state_ext set" where
  "supported_on A = {s. \<forall>a. a \<notin> A \<longrightarrow> balances s a = 0}"

(* Collision resistance of SHA-256 over the image of canonical JCS encodings *)
definition sha256_collision_resistant_on :: "addr set \<Rightarrow> bool" where
  "sha256_collision_resistant_on A \<equiv> inj_on sha256 (jcs_encode A ` supported_on A)"

section \<open>4B. Constructive Proof of JCS Injectivity & State-Root Equivalence\<close>

lemma nat_to_ascii_no_delim:
  "44 \<notin> set (nat_to_ascii n)" "125 \<notin> set (nat_to_ascii n)"
proof -
  have u44: "unat (44 :: byte) = 44" using unat_byte_of_nat[of 44] by simp
  have u125: "unat (125 :: byte) = 125" using unat_byte_of_nat[of 125] by simp
  show "44 \<notin> set (nat_to_ascii n)"
    using byte_not_in_digits[of 44 n] u44 by simp
  show "125 \<notin> set (nat_to_ascii n)"
    using byte_not_in_digits[of 125 n] u125 by simp
qed

lemma append_delim_inj:
  assumes "d \<notin> set xs1" "d \<notin> set xs2" and "xs1 @ d # ys1 = xs2 @ d # ys2"
  shows "xs1 = xs2 \<and> ys1 = ys2"
  using assms
proof (induction xs1 arbitrary: xs2)
  case Nil then show ?case by (cases xs2) auto
next
  case (Cons x xs1) then show ?case by (cases xs2) auto
qed

lemma addr_to_jcs_key_len[simp]: "length (addr_to_jcs_key a) = 64"
  by (simp add: addr_to_jcs_key_def)

lemma balances_entries_inj:
  fixes ks :: "addr list" and b1 b2 :: "addr \<Rightarrow> wad"
  assumes "concat (map (\<lambda>a. [34] @ addr_to_jcs_key a @ [34, 58] @ int_to_jcs (b1 a) @ [44]) ks) =
           concat (map (\<lambda>a. [34] @ addr_to_jcs_key a @ [34, 58] @ int_to_jcs (b2 a) @ [44]) ks)"
  shows "\<forall>a \<in> set ks. b1 a = b2 a"
  using assms
proof (induction ks)
  case Nil then show ?case by simp
next
  case (Cons a ks)
  let ?tail1 = "concat (map (\<lambda>x. [34] @ addr_to_jcs_key x @ [34, 58] @ int_to_jcs (b1 x) @ [44]) ks)"
  let ?tail2 = "concat (map (\<lambda>x. [34] @ addr_to_jcs_key x @ [34, 58] @ int_to_jcs (b2 x) @ [44]) ks)"
  have eq_stripped: "int_to_jcs (b1 a) @ 44 # ?tail1 = int_to_jcs (b2 a) @ 44 # ?tail2"
    using Cons.prems by simp
  have split: "int_to_jcs (b1 a) = int_to_jcs (b2 a) \<and> ?tail1 = ?tail2"
    using append_delim_inj[OF int_to_jcs_no_delim(1) int_to_jcs_no_delim(1) eq_stripped] .
  have head_eq: "b1 a = b2 a" using int_to_jcs_inj split by blast
  have tail_eq: "\<forall>x \<in> set ks. b1 x = b2 x" using Cons.IH split by blast
  show ?case using head_eq tail_eq by simp
qed

theorem jcs_encode_inj_on:
  assumes fin_A: "finite A"
  shows "inj_on (jcs_encode A) (supported_on A)"
proof (rule inj_onI)
  fix s1 s2 :: ledger_state_ext
  assume s1_supp: "s1 \<in> supported_on A"
    and s2_supp: "s2 \<in> supported_on A"
    and enc_eq: "jcs_encode A s1 = jcs_encode A s2"

  let ?B1 = "concat (map (\<lambda>a. [34] @ addr_to_jcs_key a @ [34, 58] @ int_to_jcs (balances s1 a) @ [44]) (sorted_list_of_set A))"
  let ?B2 = "concat (map (\<lambda>a. [34] @ addr_to_jcs_key a @ [34, 58] @ int_to_jcs (balances s2 a) @ [44]) (sorted_list_of_set A))"

  have n125_34: "(125 :: byte) \<noteq> 34" using byte_numeral_neq[of 125 34] by simp
  have n125_58: "(125 :: byte) \<noteq> 58" using byte_numeral_neq[of 125 58] by simp
  have n125_44: "(125 :: byte) \<noteq> 44" using byte_numeral_neq[of 125 44] by simp

  have no_rbrace_B1: "125 \<notin> set ?B1"
    using int_to_jcs_no_delim(3) addr_to_jcs_key_no_125 n125_34 n125_58 n125_44 by auto
  have no_rbrace_B2: "125 \<notin> set ?B2"
    using int_to_jcs_no_delim(3) addr_to_jcs_key_no_125 n125_34 n125_58 n125_44 by auto

  have stripped_hdr:
    "?B1 @ 125 # (44 # map of_char ''"promotion_allowed":'' @ bool_to_jcs (promotion_allowed s1) @
       44 # map of_char ''"proof_debt_sorry":'' @ nat_to_ascii (proof_debt_sorry s1) @
       44 # map of_char ''"realized_cash_revenue":'' @ int_to_jcs (realized_cash_revenue s1) @
       44 # map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s1) @
       44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s1) @
       44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
     ?B2 @ 125 # (44 # map of_char ''"promotion_allowed":'' @ bool_to_jcs (promotion_allowed s2) @
       44 # map of_char ''"proof_debt_sorry":'' @ nat_to_ascii (proof_debt_sorry s2) @
       44 # map of_char ''"realized_cash_revenue":'' @ int_to_jcs (realized_cash_revenue s2) @
       44 # map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s2) @
       44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s2) @
       44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    using enc_eq by (simp add: jcs_encode_def)

  from append_delim_inj[OF no_rbrace_B1 no_rbrace_B2 stripped_hdr]
  have balances_eq: "?B1 = ?B2"
    and rest1:
      "bool_to_jcs (promotion_allowed s1) @ 44 # (map of_char ''"proof_debt_sorry":'' @ nat_to_ascii (proof_debt_sorry s1) @
         44 # map of_char ''"realized_cash_revenue":'' @ int_to_jcs (realized_cash_revenue s1) @
         44 # map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s1) @
         44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s1) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       bool_to_jcs (promotion_allowed s2) @ 44 # (map of_char ''"proof_debt_sorry":'' @ nat_to_ascii (proof_debt_sorry s2) @
         44 # map of_char ''"realized_cash_revenue":'' @ int_to_jcs (realized_cash_revenue s2) @
         44 # map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s2) @
         44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s2) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  have bal_on_A: "\<forall>a \<in> A. balances s1 a = balances s2 a"
    using balances_entries_inj[OF balances_eq] set_sorted_list_of_set[OF fin_A] by simp

  have bal_eq: "balances s1 = balances s2"
  proof (rule ext)
    fix a :: addr
    show "balances s1 a = balances s2 a"
      using bal_on_A s1_supp s2_supp by (cases "a \<in> A") (auto simp: supported_on_def)
  qed

  from append_delim_inj[OF bool_to_jcs_no_delim(1) bool_to_jcs_no_delim(1) rest1]
  have prom_bytes: "bool_to_jcs (promotion_allowed s1) = bool_to_jcs (promotion_allowed s2)"
    and rest2:
      "nat_to_ascii (proof_debt_sorry s1) @ 44 # (map of_char ''"realized_cash_revenue":'' @ int_to_jcs (realized_cash_revenue s1) @
         44 # map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s1) @
         44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s1) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       nat_to_ascii (proof_debt_sorry s2) @ 44 # (map of_char ''"realized_cash_revenue":'' @ int_to_jcs (realized_cash_revenue s2) @
         44 # map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s2) @
         44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s2) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  from append_delim_inj[OF nat_to_ascii_no_delim(1) nat_to_ascii_no_delim(1) rest2]
  have sorry_bytes: "nat_to_ascii (proof_debt_sorry s1) = nat_to_ascii (proof_debt_sorry s2)"
    and rest3:
      "int_to_jcs (realized_cash_revenue s1) @ 44 # (map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s1) @
         44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s1) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       int_to_jcs (realized_cash_revenue s2) @ 44 # (map of_char ''"realized_cash_spend":'' @ int_to_jcs (realized_cash_spend s2) @
         44 # map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s2) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  from append_delim_inj[OF int_to_jcs_no_delim(1) int_to_jcs_no_delim(1) rest3]
  have rev_bytes: "int_to_jcs (realized_cash_revenue s1) = int_to_jcs (realized_cash_revenue s2)"
    and rest4:
      "int_to_jcs (realized_cash_spend s1) @ 44 # (map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s1) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       int_to_jcs (realized_cash_spend s2) @ 44 # (map of_char ''"replacement_value":'' @ int_to_jcs (replacement_value s2) @
         44 # map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  from append_delim_inj[OF int_to_jcs_no_delim(1) int_to_jcs_no_delim(1) rest4]
  have spend_bytes: "int_to_jcs (realized_cash_spend s1) = int_to_jcs (realized_cash_spend s2)"
    and rest5:
      "int_to_jcs (replacement_value s1) @ 44 # (map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       int_to_jcs (replacement_value s2) @ 44 # (map of_char ''"wall_zero_trap_active":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  from append_delim_inj[OF int_to_jcs_no_delim(1) int_to_jcs_no_delim(1) rest5]
  have repl_bytes: "int_to_jcs (replacement_value s1) = int_to_jcs (replacement_value s2)"
    and rest6: "bool_to_jcs (wall_zero_trap_active s1) = bool_to_jcs (wall_zero_trap_active s2)"
    by auto

  have prom_eq: "promotion_allowed s1 = promotion_allowed s2" using bool_to_jcs_inj[OF prom_bytes] .
  have sorry_eq: "proof_debt_sorry s1 = proof_debt_sorry s2" using nat_to_ascii_inj[OF sorry_bytes] .
  have rev_eq: "realized_cash_revenue s1 = realized_cash_revenue s2" using int_to_jcs_inj[OF rev_bytes] .
  have spend_eq: "realized_cash_spend s1 = realized_cash_spend s2" using int_to_jcs_inj[OF spend_bytes] .
  have repl_eq: "replacement_value s1 = replacement_value s2" using int_to_jcs_inj[OF repl_bytes] .
  have trap_eq: "wall_zero_trap_active s1 = wall_zero_trap_active s2" using bool_to_jcs_inj[OF rest6] .

  show "s1 = s2"
    using bal_eq prom_eq sorry_eq rev_eq spend_eq repl_eq trap_eq
    by (cases s1; cases s2) simp
qed

theorem rfc8785_state_root_equivalence:
  fixes A :: "addr set" and s1 s2 :: ledger_state_ext
  assumes fin_A: "finite A"
    and s1_supp: "s1 \<in> supported_on A"
    and s2_supp: "s2 \<in> supported_on A"
    and cr_sha: "sha256_collision_resistant_on A"
  shows "sha256 (jcs_encode A s1) = sha256 (jcs_encode A s2) \<longleftrightarrow> s1 = s2"
proof
  assume hash_eq: "sha256 (jcs_encode A s1) = sha256 (jcs_encode A s2)"
  have jcs_eq: "jcs_encode A s1 = jcs_encode A s2"
    using cr_sha hash_eq s1_supp s2_supp
    unfolding sha256_collision_resistant_on_def inj_on_def by blast
  show "s1 = s2"
    using jcs_encode_inj_on[OF fin_A] jcs_eq s1_supp s2_supp
    unfolding inj_on_def by blast
next
  assume "s1 = s2"
  then show "sha256 (jcs_encode A s1) = sha256 (jcs_encode A s2)" by simp
qed

section \<open>5. Concrete t0 Genesis State Binding\<close>

definition t0_genesis_state :: "ledger_state_ext" where
  "t0_genesis_state = \<lparr>
    realized_cash_revenue = 0,
    realized_cash_spend   = 0,
    replacement_value     = 0,
    promotion_allowed     = False,
    wall_zero_trap_active = True,
    proof_debt_sorry      = 0,
    balances              = (\<lambda>_. 0)
  \<rparr>"

lemma t0_genesis_is_strict_zero_basis:
  "is_strict_zero_basis t0_genesis_state"
  by (simp add: is_strict_zero_basis_def t0_genesis_state_def)

lemma t0_genesis_is_fail_closed:
  "is_fail_closed t0_genesis_state"
  by (simp add: is_fail_closed_def t0_genesis_state_def)

lemma t0_genesis_supported_on:
  "t0_genesis_state \<in> supported_on A"
  by (simp add: supported_on_def t0_genesis_state_def)

theorem t0_genesis_state_root_invariant:
  fixes A :: "addr set" and s' :: "ledger_state_ext"
  assumes fin_A: "finite A"
    and s'_supp: "s' \<in> supported_on A"
    and cr_sha: "sha256_collision_resistant_on A"
  shows "sha256 (jcs_encode A s') = sha256 (jcs_encode A t0_genesis_state) \<longleftrightarrow>
         (s' = t0_genesis_state \<and> is_strict_zero_basis s' \<and> is_fail_closed s')"
proof -
  have root_iff: "sha256 (jcs_encode A s') = sha256 (jcs_encode A t0_genesis_state) \<longleftrightarrow>
                  s' = t0_genesis_state"
    using rfc8785_state_root_equivalence[OF fin_A s'_supp t0_genesis_supported_on cr_sha] .
  with t0_genesis_is_strict_zero_basis t0_genesis_is_fail_closed show ?thesis
    by auto
qed

section \<open>6. Non-Overlapping JCS Entry Join & Fail-Closed Guarded Step\<close>

fun jcs_join_entries :: "bytes list \<Rightarrow> bytes" where
  "jcs_join_entries [] = []"
| "jcs_join_entries [x] = x"
| "jcs_join_entries (x # y # xs) = x @ [44] @ jcs_join_entries (y # xs)"

lemma jcs_join_entries_append_comma:
  "xs \<noteq> [] \<Longrightarrow>
   jcs_join_entries (xs @ [y]) = jcs_join_entries xs @ [44] @ y"
  by (induction xs rule: jcs_join_entries.induct) auto

definition step_ext_guarded :: "ledger_state_ext \<Rightarrow> event_ext \<Rightarrow> ledger_state_ext" where
  "step_ext_guarded s ev = (if wall_zero_trap_active s then s else step_ext s ev)"

lemma step_ext_guarded_trap_noop:
  "wall_zero_trap_active s \<Longrightarrow> step_ext_guarded s ev = s"
  by (simp add: step_ext_guarded_def)

lemma step_ext_guarded_conserves_value:
  assumes "finite A"
    and "(\<forall>src dst amt. ev = Transfer src dst amt \<longrightarrow> src \<in> A \<and> dst \<in> A)"
  shows "(\<Sum>a\<in>A. balances (step_ext_guarded s ev) a) = (\<Sum>a\<in>A. balances s a)"
proof -
  have valid_ev: "valid_event_for A ev"
    using assms(2) by (cases ev) (auto simp: valid_event_for_def)
  show ?thesis
    using step_ext_conserves_value[OF assms(1) valid_ev]
    by (cases "wall_zero_trap_active s") (simp_all add: step_ext_guarded_def)
qed

end
