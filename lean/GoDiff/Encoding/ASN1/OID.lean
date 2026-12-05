import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.OID

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let mode :: appendMode :: n :: tail := row | throw (IO.userError "expected modes and input")
  let arcs := tail.map Int.toNat
  let other := if mode = 1 then arcs ++ [1]
    else if mode = 2 then arcs.dropLast ++ [(arcs.getLast?.getD 0 + 1) % 40]
    else if mode = 3 && arcs.length > 2 then arcs.dropLast else arcs
  let encoded ← match makeObjectIdentifier arcs with
    | .error msg => throw (IO.userError msg)
    | .ok bytes => pure bytes
  let initial := if appendMode = 0 then [] else [90,51]
  let equal := if objectIdentifierEqual arcs other then 1 else 0
  return s!"{equal}:{objectIdentifierString arcs}:{encoded.length}:{hex encoded}:{hex (appendBase128Int initial n.toNat)}"
