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
  have w_pos: "(0 :: rat) < rat_of_int WAD_SCALE"
    by (simp add: WAD_SCALE_def)
  have div_rem: "x * e = mulWad x e * WAD_SCALE + (x * e) mod WAD_SCALE"
    by (simp add: mulWad_def)
  have mod_bounds: "0 \<le> (x * e) mod WAD_SCALE \<and> (x * e) mod WAD_SCALE < WAD_SCALE"
    by (simp add: WAD_SCALE_def)
  show "0 \<le> rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e)"
    using div_rem mod_bounds w_pos by (simp add: field_simps of_int_mult)
  show "rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e) < 1"
    using div_rem mod_bounds w_pos by (simp add: field_simps of_int_mult)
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
  have e_bounds: "0 \<le> rat_of_int e / rat_of_int WAD_SCALE \<and> rat_of_int e / rat_of_int WAD_SCALE \<le> 1"
    using Cons.prems by (simp add: WAD_SCALE_def)
  have step_err: "0 \<le> rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e) \<and>
                  rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e) < 1"
    using mulWad_step_error by blast
  have ind: "0 \<le> exact_scaled (rat_of_int (mulWad x e)) es - rat_of_int (apply_adjustments (mulWad x e) es) \<and>
             exact_scaled (rat_of_int (mulWad x e)) es - rat_of_int (apply_adjustments (mulWad x e) es) \<le> rat_of_nat (length es)"
    using Cons.IH Cons.prems by simp
  have scale_lin:
    "exact_scaled (rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE)) es - exact_scaled (rat_of_int (mulWad x e)) es =
     (rat_of_int x * (rat_of_int e / rat_of_int WAD_SCALE) - rat_of_int (mulWad x e)) *
     (\<Prod>f\<leftarrow>es. rat_of_int f / rat_of_int WAD_SCALE)"
    by (induction es) (auto simp: algebra_simps)
  have prod_bounds: "0 \<le> (\<Prod>f\<leftarrow>es. rat_of_int f / rat_of_int WAD_SCALE) \<and> (\<Prod>f\<leftarrow>es. rat_of_int f / rat_of_int WAD_SCALE) \<le> 1"
    using Cons.prems by (induction es) (auto simp: WAD_SCALE_def mult_le_one)
  show ?case using step_err ind scale_lin prod_bounds by (auto simp: algebra_simps)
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

theorem zmw_nonzero_spend_exceeds_1415:
  fixes s :: ledger_state
  assumes "realized_cash_spend s > 0"
  shows "zmw_total_tax_outflow (realized_cash_spend s) > mulWad (realized_cash_spend s) THRESHOLD_1415_WAD"
proof -
  let ?S = "realized_cash_spend s"
  have S_pos: "?S \<ge> 1" using assms by simp
  have exact_ineq: "?S * 145625 > ?S * 141500" using S_pos by simp
  have ceil_ge: "zmw_total_tax_outflow ?S * WAD_SCALE \<ge> ?S * 145625 * (10 :: int) ^ 13"
    by (simp add: zmw_total_tax_outflow_def mulWadUp_def ZMW_WHT_GROSSUP_WAD_def
                  ZMW_VAT_MULT_WAD_def WAD_SCALE_def algebra_simps)
  have floor_le: "mulWad ?S THRESHOLD_1415_WAD * WAD_SCALE \<le> ?S * 141500 * (10 :: int) ^ 13"
    by (simp add: mulWad_def THRESHOLD_1415_WAD_def WAD_SCALE_def algebra_simps)
  have scaled_strict: "zmw_total_tax_outflow ?S * WAD_SCALE > mulWad ?S THRESHOLD_1415_WAD * WAD_SCALE"
    using exact_ineq ceil_ge floor_le S_pos by linarith
  then show ?thesis by (simp add: WAD_SCALE_def)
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
    case False then show ?thesis using Transfer by simp
  next
    case True
    have in_A: "src \<in> A" "dst \<in> A"
      using assms(2) Transfer by (auto simp: valid_event_for_def)
    have neq: "src \<noteq> dst" using True by simp
    let ?b' = "(balances s)(src := balances s src - amt, dst := balances s dst + amt)"
    have split_sum: "(\<Sum>a\<in>A. ?b' a) = ?b' src + ?b' dst + (\<Sum>a\<in>A - {src, dst}. ?b' a)"
      using assms(1) in_A neq by (simp add: sum.remove)
    have orig_sum: "(\<Sum>a\<in>A. balances s a) = balances s src + balances s dst + (\<Sum>a\<in>A - {src, dst}. balances s a)"
      using assms(1) in_A neq by (simp add: sum.remove)
    have rest_eq: "(\<Sum>a\<in>A - {src, dst}. ?b' a) = (\<Sum>a\<in>A - {src, dst}. balances s a)"
      by (rule sum.cong) auto
    show ?thesis using Transfer True neq split_sum orig_sum rest_eq by simp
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
  have step1: "(\<Sum>a\<in>A. balances (step_ext s e) a) = (\<Sum>a\<in>A. balances s a)"
    using Cons.prems step_ext_conserves_value by simp
  have ind: "(\<Sum>a\<in>A. balances (foldl step_ext (step_ext s e) es) a) = (\<Sum>a\<in>A. balances (step_ext s e) a)"
    using Cons.IH Cons.prems by simp
  show ?case using step1 ind by simp
qed

section \<open>4A. RFC 8785 (JCS) Canonical Byte-Stream & SHA-256 State-Root Equivalence\<close>

type_synonym byte = "8 word"
type_synonym bytes = "byte list"
type_synonym digest256 = "256 word"

(* Abstract cryptographic hash function mapping canonical byte streams to 256-bit state roots *)
consts sha256 :: "bytes \<Rightarrow> digest256"

(* Canonical base-10 integer & boolean serializers (RFC 8785 Section 3.2.2) *)
fun nat_to_ascii :: "nat \<Rightarrow> bytes" where
  "nat_to_ascii n = (if n < 10 then [of_nat (48 + n)]
                     else nat_to_ascii (n div 10) @ [of_nat (48 + (n mod 10))])"

lemma nat_to_ascii_nonempty[simp]: "nat_to_ascii n \<noteq> []"
  by (induction n rule: nat_to_ascii.induct) auto

lemma nat_to_ascii_digits: "\<forall>b \<in> set (nat_to_ascii n). 48 \<le> unat b \<and> unat b \<le> 57"
  by (induction n rule: nat_to_ascii.induct) (auto simp: unat_of_nat)

lemma of_nat_digit_inj:
  assumes "a < 10" "b < 10" "(of_nat (48 + a) :: byte) = of_nat (48 + b)"
  shows "a = b"
  using assms by (metis add_left_cancel unat_of_nat mod_less less_trans numeral_Bit0_eq_double
                        add_less_cancel_left take_bit_nat_eq_self_iff take_bit_of_nat)

lemma nat_to_ascii_inj: "nat_to_ascii m = nat_to_ascii n \<Longrightarrow> m = n"
proof (induction m arbitrary: n rule: nat_less_induct)
  case (1 m)
  show ?case
  proof (cases "m < 10")
    case True
    then have len1: "length (nat_to_ascii n) = 1" using 1(2) by simp
    have "n < 10"
    proof (rule ccontr)
      assume "\<not> n < 10"
      then have "length (nat_to_ascii n) \<ge> 2"
        using nat_to_ascii_nonempty[of "n div 10"] by simp
      with len1 show False by simp
    qed
    with True 1(2) show ?thesis using of_nat_digit_inj by auto
  next
    case False
    then have len_ge2: "length (nat_to_ascii n) \<ge> 2"
      using 1(2) nat_to_ascii_nonempty[of "m div 10"] by simp
    have n_ge10: "\<not> n < 10" using len_ge2 by auto
    from False n_ge10 1(2) have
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
  using nat_to_ascii_digits by (auto simp: int_to_jcs_def dest!: bspec)

lemma int_to_jcs_inj: "int_to_jcs z1 = int_to_jcs z2 \<Longrightarrow> z1 = z2"
proof -
  assume eq: "int_to_jcs z1 = int_to_jcs z2"
  have hd_45_iff: "hd (int_to_jcs z) = 45 \<longleftrightarrow> z < 0" for z
  proof (cases "z < 0")
    case True thus ?thesis by (simp add: int_to_jcs_def)
  next
    case False
    have "hd (nat_to_ascii (nat z)) \<in> set (nat_to_ascii (nat z))"
      by (simp add: hd_in_set)
    with nat_to_ascii_digits[of "nat z"] have "48 \<le> unat (hd (nat_to_ascii (nat z)))"
      by blast
    hence "hd (nat_to_ascii (nat z)) \<noteq> 45" by auto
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
    with True same_sign show ?thesis by linarith
  next
    case False
    with same_sign eq have "nat_to_ascii (nat z1) = nat_to_ascii (nat z2)"
      by (simp add: int_to_jcs_def)
    then have "nat z1 = nat z2" by (rule nat_to_ascii_inj)
    with False same_sign show ?thesis by linarith
  qed
qed

definition bool_to_jcs :: "bool \<Rightarrow> bytes" where
  "bool_to_jcs b = (if b then [116, 114, 117, 101] else [102, 97, 108, 115, 101])"

lemma bool_to_jcs_no_delim:
  "44 \<notin> set (bool_to_jcs b)" "125 \<notin> set (bool_to_jcs b)"
  by (auto simp: bool_to_jcs_def)

lemma bool_to_jcs_inj: "bool_to_jcs b1 = bool_to_jcs b2 \<Longrightarrow> b1 = b2"
  by (auto simp: bool_to_jcs_def)

(* Fixed-width 64-char lowercase hex encoding for 256-bit addresses (RFC 8785 Section 3.2.3 key sorting) *)
definition hex_nibble :: "nat \<Rightarrow> byte" where
  "hex_nibble d = (if d < 10 then of_nat (48 + d) else of_nat (87 + d))"

definition addr_to_jcs_key :: "addr \<Rightarrow> bytes" where
  "addr_to_jcs_key a = map (\<lambda>i. hex_nibble (nat ((uint a >> (4 * i)) AND 15))) (rev [0..<64])"

(* Deterministic RFC 8785 JSON Canonicalization over a finite active address set A *)
definition jcs_encode :: "addr set \<Rightarrow> ledger_state_ext \<Rightarrow> bytes" where
  "jcs_encode A s = concat [
    [123],
    map of_char ''\"balances\":{'',
    concat (map (\<lambda>a. [34] @ addr_to_jcs_key a @ [34, 58] @ int_to_jcs (balances s a) @ [44]) (sorted_list_of_set A)),
    map of_char ''},\"promotion_allowed\":'', bool_to_jcs (promotion_allowed s),
    map of_char '',\"proof_debt_sorry\":'', nat_to_ascii (proof_debt_sorry s),
    map of_char '',\"realized_cash_revenue\":'', int_to_jcs (realized_cash_revenue s),
    map of_char '',\"realized_cash_spend\":'', int_to_jcs (realized_cash_spend s),
    map of_char '',\"replacement_value\":'', int_to_jcs (replacement_value s),
    map of_char '',\"wall_zero_trap_active\":'', bool_to_jcs (wall_zero_trap_active s),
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
  using nat_to_ascii_digits by (auto dest!: bspec)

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

  have no_rbrace_B1: "125 \<notin> set ?B1"
    using int_to_jcs_no_delim(3) by (auto simp: addr_to_jcs_key_def hex_nibble_def unat_of_nat)
  have no_rbrace_B2: "125 \<notin> set ?B2"
    using int_to_jcs_no_delim(3) by (auto simp: addr_to_jcs_key_def hex_nibble_def unat_of_nat)

  have stripped_hdr:
    "?B1 @ 125 # (map of_char '',\"promotion_allowed\":'' @ bool_to_jcs (promotion_allowed s1) @
       map of_char '',\"proof_debt_sorry\":'' @ nat_to_ascii (proof_debt_sorry s1) @
       map of_char '',\"realized_cash_revenue\":'' @ int_to_jcs (realized_cash_revenue s1) @
       map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s1) @
       map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s1) @
       map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
     ?B2 @ 125 # (map of_char '',\"promotion_allowed\":'' @ bool_to_jcs (promotion_allowed s2) @
       map of_char '',\"proof_debt_sorry\":'' @ nat_to_ascii (proof_debt_sorry s2) @
       map of_char '',\"realized_cash_revenue\":'' @ int_to_jcs (realized_cash_revenue s2) @
       map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s2) @
       map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s2) @
       map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    using enc_eq by (simp add: jcs_encode_def)

  from append_delim_inj[OF no_rbrace_B1 no_rbrace_B2 stripped_hdr]
  have balances_eq: "?B1 = ?B2"
    and rest1:
      "bool_to_jcs (promotion_allowed s1) @ 44 # (map of_char '',\"proof_debt_sorry\":'' @ nat_to_ascii (proof_debt_sorry s1) @
         map of_char '',\"realized_cash_revenue\":'' @ int_to_jcs (realized_cash_revenue s1) @
         map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s1) @
         map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s1) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       bool_to_jcs (promotion_allowed s2) @ 44 # (map of_char '',\"proof_debt_sorry\":'' @ nat_to_ascii (proof_debt_sorry s2) @
         map of_char '',\"realized_cash_revenue\":'' @ int_to_jcs (realized_cash_revenue s2) @
         map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s2) @
         map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s2) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  have bal_on_A: "\<forall>a \<in> A. balances s1 a = balances s2 a"
    using balances_entries_inj[OF balances_eq] set_sorted_list_of_set[OF fin_A] by blast

  have bal_eq: "balances s1 = balances s2"
  proof (rule ext)
    fix a :: addr
    show "balances s1 a = balances s2 a"
      using bal_on_A s1_supp s2_supp by (cases "a \<in> A") (auto simp: supported_on_def)
  qed

  from append_delim_inj[OF bool_to_jcs_no_delim(1) bool_to_jcs_no_delim(1) rest1]
  have prom_bytes: "bool_to_jcs (promotion_allowed s1) = bool_to_jcs (promotion_allowed s2)"
    and rest2:
      "nat_to_ascii (proof_debt_sorry s1) @ 44 # (map of_char '',\"realized_cash_revenue\":'' @ int_to_jcs (realized_cash_revenue s1) @
         map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s1) @
         map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s1) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       nat_to_ascii (proof_debt_sorry s2) @ 44 # (map of_char '',\"realized_cash_revenue\":'' @ int_to_jcs (realized_cash_revenue s2) @
         map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s2) @
         map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s2) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  from append_delim_inj[OF nat_to_ascii_no_delim(1) nat_to_ascii_no_delim(1) rest2]
  have sorry_bytes: "nat_to_ascii (proof_debt_sorry s1) = nat_to_ascii (proof_debt_sorry s2)"
    and rest3:
      "int_to_jcs (realized_cash_revenue s1) @ 44 # (map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s1) @
         map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s1) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       int_to_jcs (realized_cash_revenue s2) @ 44 # (map of_char '',\"realized_cash_spend\":'' @ int_to_jcs (realized_cash_spend s2) @
         map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s2) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  from append_delim_inj[OF int_to_jcs_no_delim(1) int_to_jcs_no_delim(1) rest3]
  have rev_bytes: "int_to_jcs (realized_cash_revenue s1) = int_to_jcs (realized_cash_revenue s2)"
    and rest4:
      "int_to_jcs (realized_cash_spend s1) @ 44 # (map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s1) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       int_to_jcs (realized_cash_spend s2) @ 44 # (map of_char '',\"replacement_value\":'' @ int_to_jcs (replacement_value s2) @
         map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
    by auto

  from append_delim_inj[OF int_to_jcs_no_delim(1) int_to_jcs_no_delim(1) rest4]
  have spend_bytes: "int_to_jcs (realized_cash_spend s1) = int_to_jcs (realized_cash_spend s2)"
    and rest5:
      "int_to_jcs (replacement_value s1) @ 44 # (map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s1) @ [125]) =
       int_to_jcs (replacement_value s2) @ 44 # (map of_char '',\"wall_zero_trap_active\":'' @ bool_to_jcs (wall_zero_trap_active s2) @ [125])"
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
    balances              = (\<lambda>_. 0),
    ...                   = ()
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
  using assms step_ext_conserves_value
  unfolding step_ext_guarded_def by auto

end
