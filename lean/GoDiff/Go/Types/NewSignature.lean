import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NewSignature

open GoLean.Go.Types.NewSignature

private def terms : Int → List VariadicTerm
  | 0 => []
  | 1 => [.unsupported]
  | 2 | 3 | 4 => [.slice 1]
  | 5 => [.unsupported, .slice 1]
  | 6 => [.slice 1, .unsupported]
  | 7 => [.slice 1, .slice 1]
  | 8 => [.slice 2, .slice 1]
  | _ => [.unknown]

private def collections : Int → List Nat × List Nat
  | 0 => ([], [])
  | 1 => ([0, 1], [])
  | 2 => ([], [1, 0])
  | 3 => ([0], [1])
  | 4 => ([0, 0], [1])
  | _ => ([0], [1, 0])

def main : IO Unit := runTuple fun row => do
  let [tag, receiver, results, variadic, profile] := row
    | throw (IO.userError "expected last type, receiver, results, variadic flag and profile")
  let slot (n : Int) := if n = 0 then none else some n.toNat
  if profile < 0 then
    return match newSignature (slot receiver) (slot tag) (slot results) (variadic == 1) (terms tag) with
    | .error .missingParameter => "missing"
    | .error .invalidVariadicType => "invalid"
    | .ok sig =>
      s!"{sig.receiver.getD 0} {sig.parameters.isSome} {sig.results.getD 0} {sig.variadic} {sig.typeParameters.isNone} {sig.receiverTypeParameters.isNone}"
  let (rparams, tparams) := collections profile
  let result := newSignatureType (slot receiver) (slot tag) (slot results) (variadic == 1)
    (terms tag) rparams tparams [-1, -1]
  let wire := s!"{result.outcome} {(result.indices[0]?).getD (-2)} {(result.indices[1]?).getD (-2)}"
  return match result.signature with
  | none => wire
  | some sig =>
    let ids (xs : List Nat) := "[" ++ String.intercalate "," (xs.map toString) ++ "]"
    s!"{wire} {sig.receiver.getD 0} {sig.parameters.isSome} {sig.results.getD 0} {sig.variadic} {sig.receiverTypeParameters.getD 0} {sig.typeParameters.getD 0} {ids result.receiverTypes} {ids result.types}"
