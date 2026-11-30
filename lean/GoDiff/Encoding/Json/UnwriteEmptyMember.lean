import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnwriteEmptyMember

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let raw :: duplicate :: prev :: bytes := row | throw (IO.userError "missing unwrite metadata")
  let last ← wordInput 64 raw
  return match unwriteEmptyObjectMember last (bytes.map Int.toNat) (duplicate != 0) (prev != 0) with
    | .error msg => msg
    | .ok r =>
      let body := String.intercalate "," (r.buffer.map toString)
      s!"{r.removed} {r.last.toNat} {r.removeNamespaceEntry} {r.restoreName}|{body}"
