import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnwriteObjectName

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let raw :: duplicate :: bytes := row | throw (IO.userError "missing unwrite metadata")
  let last ← wordInput 64 raw
  let render := fun bs : List Nat => String.intercalate "," (bs.map toString)
  return match unwriteOnlyObjectMemberName last (bytes.map Int.toNat) (duplicate != 0) with
    | .error error => error
    | .ok r =>
      s!"{r.last.toNat} {r.removeNamespaceEntry}|{render r.buffer}|{render r.name}"
