namespace GoLean.Math.Rand

inductive SeedSource where
  | absent
  | ordinary (panics : Bool)
  | locked
  deriving DecidableEq

inductive SeedEvent where
  | sourceSeed (seed : Int)
  | lockedSeed (seed : Int)
  deriving DecidableEq

structure SeedState where
  value : Int
  remaining : Int
  deriving DecidableEq

structure SeedResult where
  panicked : Bool
  event : Option SeedEvent
  state : Option SeedState
  deriving DecidableEq

/-- Go 1.27.0, src/math/rand/rand.go:85–93, 536–541. Project the
source seed routines to their invocation and completion. A failed
ordinary callback leaves the Read cursor untouched. -/
def randSeed (seed : Int) (receiver : Option (SeedSource × SeedState)) : SeedResult :=
  match receiver with
  | none => ⟨true, none, none⟩
  | some (kind, old) =>
    match kind with
    | .absent => ⟨true, none, some old⟩
    | .ordinary panics =>
      ⟨panics, some (.sourceSeed seed), some (if panics then old else { old with remaining := 0 })⟩
    | .locked => ⟨false, some (.lockedSeed seed), some { old with remaining := 0 }⟩

theorem randSeed_nil (seed : Int) : randSeed seed none = ⟨true, none, none⟩ := rfl

theorem randSeed_absent (seed : Int) (old : SeedState) :
    randSeed seed (some (.absent, old)) = ⟨true, none, some old⟩ := rfl

theorem randSeed_source (seed : Int) (old : SeedState) :
    randSeed seed (some (.ordinary false, old)) =
      ⟨false, some (.sourceSeed seed), some ⟨old.value, 0⟩⟩ := rfl

theorem randSeed_sourcePanic (seed : Int) (old : SeedState) :
    randSeed seed (some (.ordinary true, old)) =
      ⟨true, some (.sourceSeed seed), some old⟩ := rfl

theorem randSeed_locked (seed : Int) (old : SeedState) :
    randSeed seed (some (.locked, old)) =
      ⟨false, some (.lockedSeed seed), some ⟨old.value, 0⟩⟩ := rfl

end GoLean.Math.Rand
