import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.Seed

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let [kind, seed, value, remaining] := row | throw (IO.userError "expected seed profile")
  let state : SeedState := ⟨value, remaining⟩
  let receiver :=
    if kind == 0 then none
    else if kind == 1 then some (SeedSource.absent, state)
    else if kind == 2 || kind == 3 then some (SeedSource.ordinary (kind == 3), state)
    else some (SeedSource.locked, state)
  let result := randSeed seed receiver
  let event := match result.event with
    | none => "-"
    | some (.sourceSeed seed) => s!"seed:{seed}"
    | some (.lockedSeed seed) => s!"locked:{seed}"
  return s!"{result.panicked}:{event}:" ++
    result.state.elim "-" (fun s => s!"{s.value},{s.remaining}")
