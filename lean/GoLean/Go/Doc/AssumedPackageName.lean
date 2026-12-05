import GoLean.Path.Normalize
import GoLean.Path.Parts
import GoLean.Strconv.ParseIntegers
import GoLean.Strings.CutPrefix
import GoLean.Strings.IndexFunc
import GoLean.Unicode.Classification

namespace GoLean.Go.Doc

private def rejects (r : Nat) : Bool :=
  !((97 ≤ r && r ≤ 122) || (65 ≤ r && r ≤ 90) || (48 ≤ r && r ≤ 57) ||
    r == 95 || (128 ≤ r &&
      (Unicode.Classification.isLetter (Int.ofNat r) ||
        Unicode.Classification.isDigit (Int.ofNat r))))

/-- Go 1.27.0, src/go/doc/reader.go:989–1010. Reuse the pinned lexical
path, native-width integer parsing, prefix and UTF-8 search models. -/
def assumedPackageName (width : Nat) (path : List (BitVec 8)) : List (BitVec 8) :=
  let base := Path.base path
  let base :=
    if Strings.hasPrefix base [118] &&
        (Strconv.ParseIntegers.atoi width ((base.drop 1).map BitVec.toNat)).2 == .ok then
      let parent := Path.dir path
      if parent != [46] then Path.base parent else base
    else base
  let stem := Strings.trimPrefix base [103, 111, 45]
  match Strings.indexFunc stem (some rejects) with
  | some (index, _) => if index ≥ 0 then stem.take index.toNat else stem
  | none => stem

/-- Only a parsed version with a non-dot parent replaces the final path
component. A single go- prefix is removed before cutting at the UTF-8
byte offset of the first rejected rune. -/
theorem assumedPackageName_spec (width : Nat) (path : List (BitVec 8)) :
    assumedPackageName width path =
      let leaf := Path.base path
      let parent := Path.dir path
      let selected :=
        if Strings.hasPrefix leaf [118] = true ∧
            (Strconv.ParseIntegers.atoi width ((leaf.drop 1).map BitVec.toNat)).2 = .ok ∧
            parent ≠ [46] then Path.base parent else leaf
      let stem := (Strings.cutPrefix selected [103, 111, 45]).1
      let stop := ((Strings.indexFunc stem (some rejects)).map Prod.fst).getD (-1)
      stem.take (if stop < 0 then stem.length else stop.toNat) := by
  have cut (stem : List (BitVec 8)) (result : Option (Int × List Nat)) :
      (match result with
      | some (index, _) => if index ≥ 0 then stem.take index.toNat else stem
      | none => stem) =
        stem.take (if (result.map Prod.fst).getD (-1) < 0 then stem.length
          else ((result.map Prod.fst).getD (-1)).toNat) := by
    cases result with
    | none => simp
    | some row =>
      obtain ⟨index, trace⟩ := row
      by_cases neg : index < 0
      · simp [neg, show ¬ 0 ≤ index by omega]
      · simp [neg, show 0 ≤ index by omega]
  have selected :
      (if Strings.hasPrefix (Path.base path) [118] &&
          (Strconv.ParseIntegers.atoi width (((Path.base path).drop 1).map BitVec.toNat)).2 == .ok then
        if Path.dir path != [46] then Path.base (Path.dir path) else Path.base path
      else Path.base path) =
      (if Strings.hasPrefix (Path.base path) [118] = true ∧
          (Strconv.ParseIntegers.atoi width (((Path.base path).drop 1).map BitVec.toNat)).2 = .ok ∧
          Path.dir path ≠ [46] then Path.base (Path.dir path) else Path.base path) := by
    simp only [Bool.and_eq_true, beq_iff_eq, bne_iff_ne]
    split <;> simp_all
  simp only [assumedPackageName, selected, Strings.trimPrefix_spec]
  apply cut

end GoLean.Go.Doc
