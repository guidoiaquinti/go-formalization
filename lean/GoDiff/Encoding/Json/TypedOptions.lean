import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TypedOptions

open GoLean.Encoding.Json.TypedOptions

private def renderEntry : Entry → String
  | .marshal id => s!"m:{id}"
  | .unmarshal id => s!"u:{id}"

private def render (result : Nat × Bool) := s!"{result.1}:{result.2}"

def main : IO Unit := runTuple fun row => do
  let [beforeM, beforeU, m, u, order] := row | throw (IO.userError "expected option ids")
  let project := fun n : Int => if n < 0 then none else some n.toNat
  let before := Options.mk (project beforeM) (project beforeU)
  let a := withMarshalers m.toNat
  let b := withUnmarshalers u.toNat
  let set := initOptions.2
  let get := initOptions.1
  let mixed := if order == 0 then set (set before a) b else set (set before b) a
  return String.intercalate "|" [
    renderEntry a, renderEntry b, toString (marshalersJSONOptions m.toNat),
    toString (unmarshalersJSONOptions u.toNat), render (get before true),
    render (get before false), render (get mixed true), render (get mixed false)]
