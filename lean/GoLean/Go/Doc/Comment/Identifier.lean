import GoLean.Go.Doc.Comment.LexicalBytes
import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def decoded (bytes : Bytes) : Nat × Nat :=
  GoLean.Unicode.Utf8.decodeRuneInString (bytes.map BitVec.toNat)

private def permitAscii (head : Bool) (byte : BitVec 8) : Bool :=
  isIdentASCII byte && (!head || byte < 48 || 57 < byte)

private def letter (rune : Nat) : Bool :=
  GoLean.Unicode.Classification.isLetter (Int.ofNat rune)

private def upper (rune : Nat) : Bool :=
  GoLean.Unicode.Classification.isUpper (Int.ofNat rune)

private def scan (ascii : Bool → BitVec 8 → Bool) : Nat → Bool → Bytes → Nat
  | 0, _, _ | _, _, [] => 0
  | fuel + 1, head, byte :: tail =>
    if byte < 128 then
      if ascii head byte then 1 + scan ascii fuel false tail else 0
    else
      let (rune, width) := decoded (byte :: tail)
      if letter rune then width + scan ascii fuel false ((byte :: tail).drop width) else 0

/-- Go 1.27.0, src/go/doc/comment/parse.go:1164–1183.
The cursor advances by one ASCII byte or the UTF-8 width of
a non-ASCII letter. At most one iteration is needed per input byte. -/
def ident (bytes : Bytes) : Bytes × Bool :=
  let n := scan permitAscii bytes.length true bytes
  (bytes.take n, decide (0 < n))

/-- Go 1.27.0, src/go/doc/comment/parse.go:1150–1157. -/
def isName (bytes : Bytes) : Bool :=
  let (value, ok) := ident bytes
  if !ok || value != bytes then false else upper (decoded bytes).1

private def asciiSpec (head : Bool) (byte : BitVec 8) : Bool :=
  (65 ≤ byte && byte ≤ 90) || (97 ≤ byte && byte ≤ 122) || byte == 95 ||
    (!head && 48 ≤ byte && byte ≤ 57)

private theorem asciiAgrees : permitAscii = asciiSpec := by
  funext head byte
  have membership : byte.toNat ∈ List.range 256 := List.mem_range.mpr byte.isLt
  have exhaust : (List.range 256).all (fun n =>
    decide (permitAscii false (BitVec.ofNat 8 n) = asciiSpec false (BitVec.ofNat 8 n) ∧
      permitAscii true (BitVec.ofNat 8 n) = asciiSpec true (BitVec.ofNat 8 n))) = true := by
    decide +kernel
  have pair := of_decide_eq_true (List.all_eq_true.mp exhaust _ membership)
  have same : BitVec.ofNat 8 byte.toNat = byte :=
    BitVec.eq_of_toNat_eq (Nat.mod_eq_of_lt byte.isLt)
  cases head
  · simpa only [same] using pair.1
  · simpa only [same] using pair.2

private theorem decoded_width (b : BitVec 8) (bs : Bytes) :
    0 < (decoded (b :: bs)).2 ∧ (decoded (b :: bs)).2 ≤ (b :: bs).length := by
  simp only [decoded, List.map_cons, GoLean.Unicode.Utf8.decodeRuneInString,
    GoLean.Unicode.Utf8.decodeNonempty]
  match bs with
  | [] => simp [GoLean.Strings.runeWidth]
  | [_] => simp [GoLean.Strings.runeWidth]; split <;> omega
  | [_, _] =>
    simp [GoLean.Strings.runeWidth]
    split
    · omega
    · split <;> omega
  | _ :: _ :: _ :: _ =>
    simp [GoLean.Strings.runeWidth]
    split
    · omega
    · split
      · omega
      · split <;> omega

private theorem scan_bound (ascii : Bool → BitVec 8 → Bool) (fuel : Nat)
    (head : Bool) (bytes : Bytes) : scan ascii fuel head bytes ≤ bytes.length := by
  induction fuel generalizing head bytes with
  | zero => cases bytes <;> simp [scan]
  | succ fuel ih =>
    cases bytes with
    | nil => simp [scan]
    | cons b bs =>
      simp only [scan]
      split
      · split
        · have enough := ih false bs
          simp only [List.length_cons]
          omega
        · simp
      · split
        · have enough := ih false ((b :: bs).drop (decoded (b :: bs)).2)
          have width := (decoded_width b bs).2
          simp only [List.length_drop] at enough
          omega
        · simp

theorem ident_spec (bytes : Bytes) :
    ident bytes =
      let n := scan asciiSpec bytes.length true bytes
      (bytes.take n, decide (0 < n)) := by
  simp only [ident, asciiAgrees]

theorem ident_success (bytes : Bytes) :
    (ident bytes).2 = true ↔ (ident bytes).1 ≠ [] := by
  have bounded := scan_bound permitAscii bytes.length true bytes
  simp only [ident, decide_eq_true_eq, ← List.length_pos_iff, List.length_take,
    Nat.min_eq_left bounded]

/-- The width of one permitted identifier unit, using raw bytes to locate
    ASCII and the pinned decoder and letter table for other input. -/
def identifierWidth (head : Bool) : Bytes → Option Nat
  | [] => none
  | byte :: tail =>
    if byte < 128 then
      if asciiSpec head byte then some 1 else none
    else
      let (rune, width) := decoded (byte :: tail)
      if letter rune then some width else none

/-- A valid prefix consumes zero or more permitted units without crossing
    a rejected unit. The head-specific rule applies only to the first unit. -/
inductive IdentifierPrefix : Bool → Bytes → Nat → Prop
  | empty (head : Bool) (bytes : Bytes) : IdentifierPrefix head bytes 0
  | step {head : Bool} {bytes : Bytes} {width count : Nat}
      (allowed : identifierWidth head bytes = some width)
      (rest : IdentifierPrefix false (bytes.drop width) count) :
      IdentifierPrefix head bytes (width + count)

private theorem identifierWidth_positive (head : Bool) (bytes : Bytes) (width : Nat)
    (allowed : identifierWidth head bytes = some width) : 0 < width := by
  cases bytes with
  | nil => simp [identifierWidth] at allowed
  | cons byte tail =>
    simp only [identifierWidth] at allowed
    split at allowed
    · split at allowed <;> simp_all
      omega
    · split at allowed <;> simp_all only [Option.some.injEq, reduceCtorEq]
      subst width
      exact (decoded_width byte tail).1

private theorem scan_width_step (fuel : Nat) (head : Bool) (bytes : Bytes) :
    scan asciiSpec (fuel + 1) head bytes =
      match identifierWidth head bytes with
      | none => 0
      | some width => width + scan asciiSpec fuel false (bytes.drop width) := by
  cases bytes with
  | nil => rfl
  | cons byte tail =>
    simp only [scan, identifierWidth]
    split <;> split <;> rfl

private theorem scan_longest (fuel : Nat) (head : Bool) (bytes : Bytes)
    (enough : bytes.length ≤ fuel) :
    let count := scan asciiSpec fuel head bytes
    IdentifierPrefix head bytes count ∧
      ∀ size, IdentifierPrefix head bytes size → size ≤ count := by
  induction fuel generalizing head bytes with
  | zero =>
    have empty : bytes = [] := List.length_eq_zero_iff.mp (by omega)
    subst bytes
    refine ⟨.empty _ _, ?_⟩
    intro size candidate
    cases candidate with
    | empty => exact Nat.le_refl _
    | step allowed _ => simp [identifierWidth] at allowed
  | succ fuel ih =>
    rw [scan_width_step]
    cases first : identifierWidth head bytes with
    | none =>
      refine ⟨.empty _ _, ?_⟩
      intro size candidate
      cases candidate with
      | empty => exact Nat.le_refl _
      | step allowed _ => rw [first] at allowed; contradiction
    | some width =>
      have positive := identifierWidth_positive head bytes width first
      have tailFits : (bytes.drop width).length ≤ fuel := by
        simp only [List.length_drop]
        omega
      obtain ⟨valid, longest⟩ := ih false (bytes.drop width) tailFits
      refine ⟨.step first valid, ?_⟩
      intro size candidate
      cases candidate with
      | empty => exact Nat.zero_le _
      | step allowed rest =>
        rw [first, Option.some.injEq] at allowed
        subst_vars
        exact Nat.add_le_add_left (longest _ rest) _

/-- The reported prefix has the greatest byte length of any sequence of
    permitted identifier units. The scan budget cannot shorten it. -/
theorem ident_longest (bytes : Bytes) :
    let length := (ident bytes).1.length
    (ident bytes).1 = bytes.take length ∧
      IdentifierPrefix true bytes length ∧
      ∀ size, IdentifierPrefix true bytes size → size ≤ length := by
  have bounded := scan_bound asciiSpec bytes.length true bytes
  have longest := scan_longest bytes.length true bytes (Nat.le_refl _)
  simpa only [ident_spec, List.length_take, Nat.min_eq_left bounded, true_and] using longest

theorem ident_fuel (bytes : Bytes) (fuel : Nat) (enough : bytes.length ≤ fuel) :
    (ident bytes).1.length = scan asciiSpec fuel true bytes := by
  have lengthBound := scan_bound asciiSpec bytes.length true bytes
  have exactLength := scan_longest bytes.length true bytes (Nat.le_refl _)
  have larger := scan_longest fuel true bytes enough
  simp only [ident_spec, List.length_take, Nat.min_eq_left lengthBound]
  exact Nat.le_antisymm (larger.2 _ exactLength.1) (exactLength.2 _ larger.1)

theorem isName_spec (bytes : Bytes) :
    isName bytes = true ↔
      0 < bytes.length ∧ scan asciiSpec bytes.length true bytes = bytes.length ∧
      upper (decoded bytes).1 = true := by
  let n := scan asciiSpec bytes.length true bytes
  have bounded : n ≤ bytes.length := scan_bound _ _ _ _
  have takeAll : bytes.take n = bytes ↔ n = bytes.length := by
    constructor
    · intro h
      simpa [List.length_take, Nat.min_eq_left bounded] using congrArg List.length h
    · intro h
      simp [h]
  rw [isName, ident_spec]
  change ((if !decide (0 < n) || bytes.take n != bytes then false else upper (decoded bytes).1) = true) ↔
    0 < bytes.length ∧ n = bytes.length ∧ upper (decoded bytes).1 = true
  by_cases entire : n = bytes.length
  · by_cases nonempty : 0 < bytes.length <;> simp [entire, nonempty]
  · have short : bytes.take n ≠ bytes := fun h => entire (takeAll.mp h)
    simp [entire, short]

end GoLean.Go.Doc.Comment
