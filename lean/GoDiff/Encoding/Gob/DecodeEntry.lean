import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeEntry

open GoLean.Encoding.Gob

private def targetFor : Int → DecodeTarget
  | 0 => .pointer | 1 => .discard | 2 => .nonpointer | 3 => .nilPointer
  | 4 => .assignable | _ => .wrongType

def main : IO Unit := runTuple fun row => do
  let entry :: mode :: prior :: stream := row | throw (IO.userError "incomplete decoder profile")
  let decode := if entry == 0 then decoderDecode else decoderDecodeValue
  let initial := decode stream (targetFor mode) prior
  let (_, lines) := (List.range 3).foldl (fun (rest, results) _ =>
    let next := decode rest .pointer prior
    (next.remaining, results ++ [s!"{next.status}:{next.value}"])) (initial.remaining, [])
  return String.intercalate "|" (s!"{initial.status}:{initial.value}" :: lines)
