import GoLean.Math.Rand.SeedRecurrence

namespace GoLean.Math.Rand

private def zeroRNG : SeededSource := ⟨0, 0, List.replicate 607 0⟩

/-- Go 1.27.0, src/math/rand/rand.go:55–59. Start with a new zero
    value and pass the exact seed to the existing seeding model.
    The returned value projects the pointee, with identity checked natively. -/
def newSourcePrivate (seed : Int) : SeededSource :=
  (rngSourceSeed (some zeroRNG) seed).getD zeroRNG

theorem newSourcePrivate_seed (seed : Int) :
    newSourcePrivate seed = newSource seed := rfl

theorem newSourcePrivate_shape (seed : Int) :
    (newSourcePrivate seed).tap = 0 ∧ (newSourcePrivate seed).feed = 334 ∧
    (newSourcePrivate seed).vector.length = 607 :=
  newSource_shape seed

theorem newSourcePrivate_word (seed : Int) (index : Nat) :
    (newSourcePrivate seed).vector[index]? =
      seedTable[index]?.map (seededWord (seedAdvance (20 + 3 * index) (normalizeSeed seed))) :=
  newSource_word seed index

end GoLean.Math.Rand
