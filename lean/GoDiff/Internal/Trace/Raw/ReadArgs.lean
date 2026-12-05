import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.ReadArgs

open GoLean.Internal.Trace.Raw

private def namesFrom (bytes : List Int) : List (List Nat) :=
  (bytes.foldl (fun (complete, current) byte =>
    if byte == -1 then (current.reverse :: complete, [])
    else (complete, byte.toNat :: current)) ([], [])).1.reverse

def main : IO Unit := runTuple fun row => do
  let _ :: row := row | throw (IO.userError "expected input row")
  let line := row.takeWhile (· != -2)
  let names := namesFrom (row.drop (line.length + 1))
  return match readArgs (line.map Int.toNat) names with
    | .error (.argument code) => s!"error {code}"
    | .error .nameMismatch => "error 4"
    | .error .trailingText => "error 5"
    | .ok values => String.intercalate " " ("ok" :: values.map toString)
