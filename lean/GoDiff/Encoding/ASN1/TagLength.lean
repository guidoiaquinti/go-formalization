import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.TagLength

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let n :: mode :: cl :: compound :: tag :: len :: offset :: payloadSize :: data := row.map Int.toNat
    | throw (IO.userError "incomplete TLV header profile")
  let initial := if mode = 0 then [] else [90,51]
  let size := lengthLength n
  let payload := appendLength initial n
  let header := appendTagAndLength initial ⟨cl, compound == 1, tag, len⟩
  match parseTagAndLength (data ++ List.replicate payloadSize 0) offset with
  | .error msg => throw (IO.userError msg)
  | .ok (parsed,next) =>
    return s!"{size}:{hex payload}:{hex header}:{parsed.tagClass}:{if parsed.compound then 1 else 0}:{parsed.tag}:{parsed.length}:{next}"
