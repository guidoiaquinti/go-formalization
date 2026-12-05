namespace GoLean.Math.Rand

private def drawBelow (bound limit : Nat) : List Nat → Option Nat × Nat
  | [] => (none, 1)
  | word :: rest =>
    if word ≤ limit then (some (word % bound), 1)
    else
      let (value, pulls) := drawBelow bound limit rest
      (value, pulls + 1)

/-- Go 1.27.0, src/math/rand/rand.go:120–150. A finite source script
panics when exhausted; the result records the number of attempted draws. -/
def bounded (width : Nat) (bound : Int) (words : List Nat) : Option Nat × Nat :=
  if bound ≤ 0 then (none, 0)
  else
    let n := bound.toNat
    if n &&& (n - 1) == 0 then
      (words.head?.map (· &&& (n - 1)), 1)
    else drawBelow n (2 ^ width - 1 - (2 ^ width) % n) words

def randInt31n := bounded 31
def randInt63n := bounded 63

private theorem drawBelow_range (bound limit : Nat) (positive : 0 < bound)
    (words : List Nat) (value : Nat) (returned : (drawBelow bound limit words).1 = some value) :
    value < bound := by
  induction words with
  | nil => simp [drawBelow] at returned
  | cons word rest ih =>
    simp only [drawBelow] at returned
    split at returned
    · simp only [Option.some.injEq] at returned
      rw [← returned]
      exact Nat.mod_lt word positive
    · exact ih returned

private theorem bounded_range (width : Nat) (bound : Int) (words : List Nat)
    (value : Nat) (returned : (bounded width bound words).1 = some value) :
    value < bound.toNat := by
  unfold bounded at returned
  split at returned
  · simp at returned
  · rename_i positive
    dsimp only at returned
    split at returned
    · cases words with
      | nil => simp at returned
      | cons word rest =>
        simp only [List.head?_cons, Option.map_some, Option.some.injEq] at returned
        rw [← returned]
        have h : 0 < bound.toNat := by omega
        have hn : word &&& (bound.toNat - 1) ≤ bound.toNat - 1 := Nat.and_le_right
        omega
    · exact drawBelow_range _ _ (by omega) words value returned

theorem randInt31n_range (bound : Int) (words : List Nat) (value : Nat)
    (returned : (randInt31n bound words).1 = some value) : value < bound.toNat :=
  bounded_range 31 bound words value returned

theorem randInt63n_range (bound : Int) (words : List Nat) (value : Nat)
    (returned : (randInt63n bound words).1 = some value) : value < bound.toNat :=
  bounded_range 63 bound words value returned

theorem randInt31n_invalid (bound : Int) (words : List Nat) (invalid : bound ≤ 0) :
    randInt31n bound words = (none, 0) := by simp [randInt31n, bounded, invalid]

theorem randInt63n_invalid (bound : Int) (words : List Nat) (invalid : bound ≤ 0) :
    randInt63n bound words = (none, 0) := by simp [randInt63n, bounded, invalid]

theorem randInt31n_rejectBoundary :
    randInt31n 3 [2147483647, 2147483645] = (some 2, 2) := by decide

theorem randInt63n_rejectBoundary :
    randInt63n 3 [9223372036854775807, 9223372036854775805] = (some 2, 2) := by decide

end GoLean.Math.Rand
