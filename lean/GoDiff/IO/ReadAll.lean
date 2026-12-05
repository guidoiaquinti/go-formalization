import GoDiff.Math.Bits.Tuple
import GoLean.IO.ReadAll

private def reads (fuel : Nat) (wire : List Int) : List (List Int × Nat) :=
  match fuel, wire with
  | n+1, count :: failure :: rest =>
    (rest.take count.toNat, failure.toNat) :: reads n (rest.drop count.toNat)
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let _ :: wire := row | throw (IO.userError "expected case marker")
  let (bytes, err) := GoLean.IO.readAll (reads wire.length wire)
  return String.intercalate " " (toString err :: bytes.map toString)
