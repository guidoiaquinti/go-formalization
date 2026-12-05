import Init.Data.List.Lex
import Init.Data.List.Sort.Lemmas

namespace GoLean.Go.Doc

private def ordered (a b : List UInt8) : Bool := !b.lex a

/-- The input represents a nil map or a complete enumeration of its keys.
    Go strings are represented by raw bytes. The result is always a nonnil
    slice, even for an empty or nil map. The sorting backend is abstracted
    by a sort using the same byte order.
    Source: go1.27.0, src/go/doc/reader.go:820–829. -/
def sortedKeys (keys : Option (List (List UInt8))) : Option (List (List UInt8)) :=
  some ((keys.getD []).mergeSort ordered)

private theorem ordered_iff (a b : List UInt8) : ordered a b = true ↔ a ≤ b := by
  simp [ordered, ← List.not_lt]

theorem sortedKeys_spec (keys : Option (List (List UInt8))) :
    ∃ result, sortedKeys keys = some result ∧
      result.Perm (keys.getD []) ∧ result.Pairwise (· ≤ ·) := by
  refine ⟨_, rfl, List.mergeSort_perm _ _, ?_⟩
  apply List.Pairwise.imp (fun h => (ordered_iff _ _).mp h)
  apply List.pairwise_mergeSort
  · intro a b c ab bc
    exact (ordered_iff a c).mpr (List.le_trans ((ordered_iff a b).mp ab) ((ordered_iff b c).mp bc))
  · intro a b
    simpa only [Bool.or_eq_true, ordered_iff] using List.le_total a b

theorem sortedKeys_strict (keys : Option (List (List UInt8))) (unique : (keys.getD []).Nodup) :
    ∃ result, sortedKeys keys = some result ∧
      result.Perm (keys.getD []) ∧ result.Pairwise (· < ·) := by
  obtain ⟨result, equal, perm, sorted⟩ := sortedKeys_spec keys
  have nodup := perm.symm.nodup unique
  refine ⟨result, equal, perm, (sorted.and nodup).imp ?_⟩
  intro a b h
  apply List.not_le.mp
  intro reverse
  exact h.2 (List.le_antisymm h.1 reverse)

theorem sortedKeys_orderIndependent (first second : Option (List (List UInt8)))
    (same : (first.getD []).Perm (second.getD [])) :
    sortedKeys first = sortedKeys second := by
  obtain ⟨a, h1, pa, sa⟩ := sortedKeys_spec first
  obtain ⟨b, h2, pb, sb⟩ := sortedKeys_spec second
  rw [h1, h2]
  congr 1
  apply List.Perm.eq_of_pairwise (le := (· ≤ ·))
  · intro _ _ _ _ ab ba
    exact List.le_antisymm ab ba
  · exact sa
  · exact sb
  · exact (pa.trans same).trans pb.symm

end GoLean.Go.Doc
