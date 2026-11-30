import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.TJS

def main : IO Unit := runTuple fun row => do
  let prior :: stack :: bytes := row | throw (IO.userError "expected JavaScript starting context")
  let depth := if stack < 0 then [] else [stack]
  let (state, js, depth, n) :=
    GoLean.Html.Template.tJS (BitVec.ofInt 8 prior) depth (bytes.map Int.toNat)
  return s!"{state} {js.toNat} {depth.head?.getD (-1)} {n}"
