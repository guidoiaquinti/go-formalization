import GoLean.Math.Big.RatConstruct
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big

private def wire (state : RatValue) :=
  s!"{state.numerator}/{if state.denominator == 0 then 1 else state.denominator}"

private def updateWire (u : RatUpdate) :=
  (if u.failed then "panic:" else "ok:") ++ wire u.state

def main : IO Unit := runTuple fun row => do
  let [a, b, x, y, u, initial] := row | throw (IO.userError "expected rational input and receiver fields")
  let x := BitVec.ofInt 64 x
  let y := BitVec.ofInt 64 y
  let u ← wordInput 64 u
  let old : RatValue := ⟨initial, 9⟩
  let constructed := newRat x y
  let observed := if constructed.failed then ⟨0, 0⟩ else constructed.state
  return String.intercalate "|" [updateWire (ratSetFrac old a b), updateWire (ratSetFrac64 old x y),
    (if constructed.failed then "panic" else wire constructed.state), wire (ratSetInt a),
    wire (ratSetInt64 x), wire (ratSetUint64 u), toString (ratSign observed), toString (ratIsInt observed)]
