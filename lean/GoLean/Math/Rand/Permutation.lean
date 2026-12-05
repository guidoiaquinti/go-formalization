import GoLean.Math.Rand.IntRange

namespace GoLean.Math.Rand

structure PermutationResult where
  status : String
  pulls : Nat
  output : List Nat
  deriving DecidableEq

private def permSteps (i : Nat) (words : List Nat) (out : List Nat) : Nat → PermutationResult
  | 0 => ⟨"ok", 0, out⟩
  | steps + 1 =>
    let (choice, pulls) := randIntn (i + 1) words
    match choice with
    | none => ⟨"source", pulls, []⟩
    | some j =>
      let next := (out ++ [out[j]?.getD 0]).set j i
      let result := permSteps (i + 1) (words.drop pulls) next steps
      { result with pulls := pulls + result.pulls }

/-- Go 1.27.0, src/math/rand/rand.go:229–242. The filled prefix records the
inside-out writes, including the draw for the first element. -/
def randPerm (n : Int) (words : List Nat) : PermutationResult :=
  if n < 0 then ⟨"invalid", 0, []⟩ else permSteps 0 words [] n.toNat

structure ShuffleResult where
  status : String
  pulls : Nat
  swaps : List (Nat × Nat)
  deriving DecidableEq

private def shuffleSteps : Nat → List Nat → Nat → ShuffleResult
  | 0, _, _ => ⟨"ok", 0, []⟩
  | i + 1, words, panicAt =>
    let bound := i + 2
    let (choice, pulls) :=
      if bound ≤ 2^31 - 1 then randInt31nScaled bound words else randInt63n bound words
    match choice with
    | none => ⟨"source", pulls, []⟩
    | some j =>
      if panicAt == 1 then ⟨"swap", pulls, [(i + 1, j)]⟩
      else
        let result := shuffleSteps i (words.drop pulls) (panicAt - 1)
        ⟨result.status, pulls + result.pulls, (i + 1, j) :: result.swaps⟩

/-- Go 1.27.0, src/math/rand/rand.go:247–264. The callback trace includes
a final panicking invocation. Zero means no injected callback panic. -/
def randShuffle (n : Int) (words : List Nat) (panicAt : Nat) : ShuffleResult :=
  if n < 0 then ⟨"invalid", 0, []⟩ else shuffleSteps (n.toNat - 1) words panicAt

structure NewResult where
  source : Nat
  wide : Option Nat
  readVal : Nat
  readPos : Nat

/-- Go 1.27.0, src/math/rand/rand.go:78–81. The token denotes the source
interface including its dynamic type, not a dereferenced pointer. -/
def randNew (source : Nat) (wide : Bool) : NewResult :=
  ⟨source, if wide then some source else none, 0, 0⟩

theorem randPerm_singletonDraws :
    randPerm 1 [2^63 - 1] = ⟨"ok", 1, [0]⟩ := by decide

theorem randPerm_exhaustedSingleton :
    randPerm 1 [] = ⟨"source", 1, []⟩ := by decide

theorem randPerm_insideOut :
    randPerm 3 [0, 0, 0] = ⟨"ok", 3, [2, 0, 1]⟩ := by decide

theorem randPerm_empty (words : List Nat) : randPerm 0 words = ⟨"ok", 0, []⟩ := rfl

theorem randShuffle_singleton (words : List Nat) (panicAt : Nat) :
    randShuffle 1 words panicAt = ⟨"ok", 0, []⟩ := rfl

theorem randShuffle_panickingSwap :
    randShuffle 3 [2^63 - 1, 0] 1 = ⟨"swap", 1, [(2, 2)]⟩ := by decide

theorem randShuffle_wideFirst :
    randShuffle (2^31) [2^62] 1 = ⟨"swap", 1, [(2^31 - 1, 0)]⟩ := by decide

theorem randNew_sourceFields (source : Nat) (wide : Bool) :
    (randNew source wide).source = source ∧
    (randNew source wide).wide = (if wide then some source else none) ∧
    (randNew source wide).readVal = 0 ∧ (randNew source wide).readPos = 0 := by
  cases wide <;> simp [randNew]

end GoLean.Math.Rand
