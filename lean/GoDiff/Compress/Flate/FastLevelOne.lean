import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Flate.FastLevelOne

open GoLean.Compress.Flate

private def render (out : TokenState) (size : Nat) : String :=
  let words := if size < 13 then [] else (List.range out.n.toNat).map (fun i => (out.backing i).toNat)
  s!"{out.n.toNat}:" ++ String.intercalate "," (words.map toString)

private def encodePair (mode : Int) (first second : Array (BitVec 8))
    (empty : TokenState) (level : Int) : IO (FastHistory.History × TokenState × TokenState) := do
  let threshold := FastHistory.resetThreshold
  if level ≥ 5 then
    let encode := if level == 5 then encodeLevelFive else encodeLevelSix
    let some (state, firstOut) := encode {} empty first
      | throw (IO.userError "first encode failed")
    let state := if mode == 1 then { state with history := FastHistory.reset state.history }
      else if mode == 2 then
        let shift := fun pos => if pos == 0 then 0 else pos - state.history.current + threshold
        { history := { state.history with current := threshold }
          short := state.short.map fun (hash, pos) => (hash, shift pos)
          long := state.long.map fun (hash, recent, older) => (hash, shift recent, shift older) }
      else state
    let some (state, secondOut) := encode state empty second
      | throw (IO.userError "second encode failed")
    return (state.history, firstOut, secondOut)
  else if level == 4 then
    let some (state, firstOut) := encodeLevelFour {} empty first
      | throw (IO.userError "first encode failed")
    let state := if mode == 1 then { state with history := FastHistory.reset state.history }
      else if mode == 2 then
        let shift := fun (table : List (Nat × Int)) =>
          table.map fun (hash, pos) => (hash, pos - state.history.current + threshold)
        { history := { state.history with current := threshold }
          short := shift state.short
          long := shift state.long }
      else state
    let some (state, secondOut) := encodeLevelFour state empty second
      | throw (IO.userError "second encode failed")
    return (state.history, firstOut, secondOut)
  else if level == 3 then
    let some (state, firstOut) := encodeLevelThree {} empty first
      | throw (IO.userError "first encode failed")
    let state := if mode == 1 then { state with history := FastHistory.reset state.history }
      else if mode == 2 then
        let shift := fun pos => if pos == 0 then 0 else pos - state.history.current + threshold
        { history := { state.history with current := threshold }
          table := state.table.map fun (hash, recent, older) => (hash, shift recent, shift older) }
      else state
    let some (state, secondOut) := encodeLevelThree state empty second
      | throw (IO.userError "second encode failed")
    return (state.history, firstOut, secondOut)
  else
    let encode := if level == 1 then encodeLevelOne else encodeLevelTwo
    let some (state, firstOut) := encode {} empty first
      | throw (IO.userError "first encode failed")
    let state := if mode == 1 then { state with history := FastHistory.reset state.history }
      else if mode == 2 then
        let current := state.history.current
        { history := { state.history with current := threshold }
          table := state.table.map fun (hash, pos) => (hash, pos - current + threshold) }
      else state
    let some (state, secondOut) := encode state empty second
      | throw (IO.userError "second encode failed")
    return (state.history, firstOut, secondOut)

def main : IO Unit := runTuple fun row => do
  let level :: mode :: n :: tail := row | throw (IO.userError "expected block lengths")
  let bytes := tail.map (BitVec.ofInt 8)
  let first := (bytes.take n.toNat).toArray
  let second := (bytes.drop n.toNat).toArray
  let empty : TokenState := ⟨0, 0, fun _ => 0, fun _ => 0, fun _ => 0, fun _ => 0⟩
  let (history, firstOut, secondOut) ← encodePair mode first second empty level
  return s!"{history.current} {history.bytes.size}|" ++
    render firstOut first.size ++ "|" ++ render secondOut second.size
