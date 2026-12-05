import GoLean.Math.Rand.Words

namespace GoLean.Math.Rand

/-- Go 1.27.0, src/math/rand/rand.go:321–324 and 436–438.
The package wrapper looks up the installed Rand and delegates to its method. -/
def globalUint32 (installed : WordState) : WordResult := randUint32 installed

theorem globalUint32_high (word : BitVec 63)
    (wide : Option (Option (BitVec 64))) :
    globalUint32 (some ⟨some word, none, wide⟩) =
      (some (word.toNat / 2^31), [.int63]) :=
  randUint32_high word none wide

theorem globalUint32_callbackPanic (wide : Option (Option (BitVec 64))) :
    globalUint32 (some ⟨none, none, wide⟩) = (none, [.int63]) := rfl

theorem globalUint32_nilSource : globalUint32 none = (none, []) := rfl

end GoLean.Math.Rand
