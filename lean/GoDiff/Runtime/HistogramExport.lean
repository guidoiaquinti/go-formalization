import GoLean.Runtime.HistogramExport
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.HistogramExport

private def fixtureCount (selected : Int) (count : Counter) (i : Nat) : Counter :=
  if selected = -2 then count + BitVec.ofNat 64 i
  else if selected = i then count else 0

def main : IO Unit := runTuple fun row => do
  let [mode, kind, hasPointer, priorLen, buckets, selected, counter, scalar] := row |
    throw (IO.userError "invalid histogram export fixture")
  let prior := if priorLen < 0 then none else some (List.replicate priorLen.toNat 9)
  let value : Value := ⟨kind != 0, if hasPointer != 0 then some prior else none, ← wordInput 64 scalar⟩
  let marker ← wordInput 64 counter
  let count := fixtureCount selected marker
  let result := if mode == 0 then float64HistOrInit value buckets.toNat
    else write value (count 0) ((List.range 160).map (fun i => count (i+1))) (count 161)
  let slice := match result.counts with
    | none => "nil"
    | some values => "[" ++ String.intercalate "," (values.map (fun (n : Counter) => toString n.toNat)) ++ "]"
  return s!"{result.panic}|{result.histogramReused}|{result.countsReused}|{result.scalar.toNat}|{result.bucketLength}|{slice}"
