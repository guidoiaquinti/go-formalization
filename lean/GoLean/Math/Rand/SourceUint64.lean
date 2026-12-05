import GoLean.Math.Rand.NewSource
import Init.Data.BitVec.Lemmas

namespace GoLean.Math.Rand

private def retreat (cursor : Nat) : Nat :=
  if cursor = 0 then 606 else cursor - 1

/-- Go 1.27.0, src/math/rand/rng.go:238–252. Project valid cursors
    and the vector as raw words. Signed addition and the final unsigned
    conversion together return the same low 64 bits as BitVec addition. -/
def rngSourceUint64 (receiver : Option SeededSource) : Option (BitVec 64 × SeededSource) := do
  let old ← receiver
  let tap := retreat old.tap
  let feed := retreat old.feed
  let tapWord ← old.vector[tap]?
  let feedWord ← old.vector[feed]?
  let result := feedWord + tapWord
  return (result, ⟨tap, feed, old.vector.set feed result⟩)

private theorem retreat_mod (cursor : Nat) (valid : cursor < 607) :
    retreat cursor = (cursor + 606) % 607 := by
  by_cases zero : cursor = 0
  · simp [retreat, zero]
  · simp only [retreat, zero, ite_false]
    omega

theorem rngSourceUint64_step (old : SeededSource)
    (tapValid : old.tap < 607) (feedValid : old.feed < 607) (full : old.vector.length = 607) :
    let tap := (old.tap + 606) % 607
    let feed := (old.feed + 606) % 607
    let result := BitVec.ofNat 64
      ((old.vector[feed]?.getD 0).toNat + (old.vector[tap]?.getD 0).toNat)
    rngSourceUint64 (some old) =
      some (result, ⟨tap, feed, old.vector.take feed ++ result :: old.vector.drop (feed + 1)⟩) := by
  have tapIn : (old.tap + 606) % 607 < old.vector.length := by omega
  have feedIn : (old.feed + 606) % 607 < old.vector.length := by omega
  simp [rngSourceUint64, bind, Option.bind, pure, Pure.pure, retreat_mod _ tapValid,
    retreat_mod _ feedValid, List.getElem?_eq_getElem tapIn,
    List.set_eq_take_append_cons_drop, feedIn, BitVec.add_def]

theorem rngSourceUint64_nil : rngSourceUint64 none = none := rfl

end GoLean.Math.Rand
