import GoLean.Internal.FmtSort.Compare

namespace GoLean.Internal.FmtSort

/-- None denotes a valid non-map reflect.Value. A map supplies its snapshot
of key/value pairs in iteration order to the stable sort.
Go 1.27.0, src/internal/fmtsort/sort.go:49–63. -/
def sort (entries : Option (List (Key × α))) : Option (List (Key × α)) :=
  entries.map fun values =>
    values.mergeSort fun a b => decide (compare a.1 b.1 ≤ 0)

theorem sort_notMap : sort (α := α) none = none := rfl

theorem sort_preservesLength (entries : List (Key × α)) :
    (sort (some entries)).map List.length = some entries.length := by
  simp [sort]

/-- Reordering preserves every complete entry, including its associated value. -/
theorem sort_perm (entries : List (Key × α)) :
    ∃ ordered, sort (some entries) = some ordered ∧ ordered.Perm entries := by
  exact ⟨_, rfl, List.mergeSort_perm _ _⟩

/-- Sorting only requires a total, transitive order on keys in this snapshot.
Comparing unlike key types can violate transitivity because Go returns minus one
in both directions. -/
theorem sort_pairwise (entries : List (Key × α))
    (trans : ∀ a ∈ entries, ∀ b ∈ entries, ∀ c ∈ entries,
      compare a.1 b.1 ≤ 0 → compare b.1 c.1 ≤ 0 → compare a.1 c.1 ≤ 0)
    (total : ∀ a ∈ entries, ∀ b ∈ entries,
      compare a.1 b.1 ≤ 0 ∨ compare b.1 a.1 ≤ 0) :
    ∃ ordered, sort (some entries) = some ordered ∧
      ordered.Pairwise (fun a b => compare a.1 b.1 ≤ 0) := by
  let order : (Key × α) → (Key × α) → Bool := fun a b => decide (compare a.1 b.1 ≤ 0)
  let restricted : {p // p ∈ entries} → {p // p ∈ entries} → Bool :=
    fun a b => order a.val b.val
  have transRestricted : ∀ a b c, restricted a b → restricted b c → restricted a c := by
    intro a b c hab hbc
    simpa [restricted, order] using
      trans a.val a.property b.val b.property c.val c.property
        (by simpa [restricted, order] using hab) (by simpa [restricted, order] using hbc)
  have totalRestricted : ∀ a b, restricted a b || restricted b a := by
    intro a b
    simpa [restricted, order] using total a.val a.property b.val b.property
  have pairwise := List.pairwise_mergeSort transRestricted totalRestricted entries.attach
  refine ⟨entries.mergeSort order, rfl, ?_⟩
  have mapped : (entries.attach.mergeSort restricted).map Subtype.val =
      entries.mergeSort order := by
    rw [List.map_mergeSort (s := order) (fun _ _ _ _ => rfl), List.attach_map_subtype_val]
  rw [← mapped, List.pairwise_map]
  simpa [restricted, order] using pairwise

open Float.Model Float.Model.UnpackedFloat

/-- A fixed-length lexicographic representation of the float comparison classes. -/
private def rank : UnpackedFloat → List Int
  | .notANumber => [0, 0, 0]
  | .infinity .negative => [1, 0, 0]
  | .finite .negative m e _ => [2, -e, -(m : Int)]
  | .zero _ => [3, 0, 0]
  | .finite .positive m e _ => [4, e, m]
  | .infinity .positive => [5, 0, 0]

private theorem rank_lt (a b : UnpackedFloat) :
    (if b.isNaN then false else a.isNaN || a.lt b) = true ↔ rank a < rank b := by
  cases a <;> (try cases ‹Sign›) <;> cases b <;> (try cases ‹Sign›)
  all_goals simp [rank, UnpackedFloat.isNaN, UnpackedFloat.lt, UnpackedFloat.compare,
    List.cons_lt_cons_iff, Int.compare_eq_ite_le, Nat.compare_eq_ite_le,
    Ordering.then, Ordering.swap]
  · decide
  · rename_i m e hm n f hn
    by_cases h₁ : e ≤ f <;> by_cases h₂ : f ≤ e <;>
      by_cases h₃ : m ≤ n <;> by_cases h₄ : n ≤ m <;>
      simp [h₁, h₂, h₃, h₄] <;> omega
  · rename_i m e hm n f hn
    by_cases h₁ : e ≤ f <;> by_cases h₂ : f ≤ e <;>
      by_cases h₃ : m ≤ n <;> by_cases h₄ : n ≤ m <;>
      simp [h₁, h₂, h₃, h₄] <;> omega

private def floatRank (f : Float) : List Int := rank f.toModel.unpack

private theorem floatPrecedes_rank (a b : Float) :
    floatPrecedes a b = true ↔ floatRank a < floatRank b := by
  change (if b.toModel.unpack.isNaN then false
    else a.toModel.unpack.isNaN || decide (a.toModel.unpack.lt b.toModel.unpack = true)) = true ↔ _
  simpa [floatRank] using rank_lt a.toModel.unpack b.toModel.unpack

private theorem rank_length (f : UnpackedFloat) : (rank f).length = 3 := by
  cases f <;> (try cases ‹Sign›) <;> rfl

private theorem append_lt_lex {a b c d : List Int} (sameLength : a.length = c.length) :
    a ++ b < c ++ d ↔ a < c ∨ (a = c ∧ b < d) := by
  induction a generalizing c with
  | nil => cases c <;> simp_all
  | cons x xs ih =>
    cases c with
    | nil => simp at sameLength
    | cons y ys =>
      have lengths : xs.length = ys.length := by simpa using sameLength
      simp only [List.cons_append, List.cons_lt_cons_iff, List.cons.injEq, ih lengths]
      grind

private def keyRank : Key → List Int
  | .signed a => [a]
  | .unsigned a => [a]
  | .floating a => floatRank a
  | .complex ar ai => floatRank ar ++ floatRank ai
  | .boolean b => [b.toNat]
  | .bytes a => a
  | .arrayPair a b | .structPair a b => [a, b]

private theorem lexSign_nonpos (a b : List Int) :
    (if a < b then (-1 : Int) else if b < a then 1 else 0) ≤ 0 ↔ a ≤ b := by
  by_cases less : a < b
  · simp [less, List.le_of_lt less]
  · simp [less]
    split <;> simp_all

private theorem cmp_le_rank (a b : Key) (same : keyKind a = keyKind b) :
    GoLean.Internal.FmtSort.compare a b ≤ 0 ↔ keyRank a ≤ keyRank b := by
  cases a <;> cases b <;> simp [keyKind] at same
  · rw [compare_signed]
    simpa [keyRank, Slices.compareInt, List.cons_lt_cons_iff] using
      lexSign_nonpos [_] [_]
  · rename_i a b
    rw [compare_unsigned]
    simpa [keyRank, List.cons_lt_cons_iff] using lexSign_nonpos [↑a] [↑b]
  · rw [compare_floating]
    simpa [keyRank, floatPrecedes_rank] using lexSign_nonpos (floatRank _) (floatRank _)
  · rename_i ar ai br bi
    have lengths (x y : Float) : (floatRank x).length = (floatRank y).length := by
      simp [floatRank, rank_length]
    rw [compare_complex]
    simp only [keyRank, floatPrecedes_rank]
    rw [← List.not_lt, append_lt_lex (lengths br ar)]
    by_cases first : floatRank ar < floatRank br
    · have backward : ¬ floatRank br < floatRank ar := List.not_lt.mpr (List.le_of_lt first)
      have unequal : floatRank br ≠ floatRank ar := by
        intro equal
        rw [equal] at first
        exact List.lt_irrefl _ first
      simp [first, backward, unequal]
    · by_cases second : floatRank br < floatRank ar
      · simp [first, second]
      · have equal : floatRank ar = floatRank br :=
          Std.le_antisymm (List.not_lt.mp second) (List.not_lt.mp first)
        simpa [equal, List.lt_irrefl] using lexSign_nonpos (floatRank ai) (floatRank bi)
  · rename_i a b
    cases a <;> cases b <;> decide
  · exact (compare_bytes _ _).symm ▸ lexSign_nonpos _ _
  · rename_i a b c d
    rw [compare_array]
    simpa [keyRank, List.cons_lt_cons_iff, eq_comm] using lexSign_nonpos [a, b] [c, d]
  · rename_i a b c d
    rw [compare_struct]
    simpa [keyRank, List.cons_lt_cons_iff, eq_comm] using lexSign_nonpos [a, b] [c, d]

/-- A reflected map has one modeled key type throughout its snapshot. The
    comparator on such a snapshot is total and transitive, including the
    NaN and signed-zero equivalence classes for float and complex keys. -/
theorem sort_homogeneous (entries : List (Key × α))
    (homogeneous : ∀ a ∈ entries, ∀ b ∈ entries, keyKind a.1 = keyKind b.1) :
    ∃ ordered, sort (some entries) = some ordered ∧
      ordered.Pairwise (fun a b => compare a.1 b.1 ≤ 0) := by
  apply sort_pairwise
  · intro a ha b hb c hc hab hbc
    rw [cmp_le_rank _ _ (homogeneous a ha c hc)]
    exact List.le_trans ((cmp_le_rank _ _ (homogeneous a ha b hb)).mp hab)
      ((cmp_le_rank _ _ (homogeneous b hb c hc)).mp hbc)
  · intro a ha b hb
    rw [cmp_le_rank _ _ (homogeneous a ha b hb), cmp_le_rank _ _ (homogeneous b hb a ha)]
    exact List.le_total _ _

end GoLean.Internal.FmtSort
