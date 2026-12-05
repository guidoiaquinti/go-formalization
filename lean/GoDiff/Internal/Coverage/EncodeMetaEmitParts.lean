import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.EncodeMetaEmitParts

open GoLean.Internal.Coverage.EncodeMeta

private def response (plan : Int) (count : Nat) : WriteReply :=
  match plan with
  | 1 => ⟨count/2, 0⟩
  | 2 => ⟨count/2, 1⟩
  | 3 => ⟨count, 2⟩
  | _ => ⟨count, 0⟩

private def wire (data : List Nat) : String := ":" ++ String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let [word, size, offset, prior, plan, second] := row
    | throw (IO.userError "expected emission profile")
  let payload := (List.range size.toNat).map (· + 128)
  let (bytes, wordErr) := wrUint32 prior.toNat word.toNat (response plan 4)
  let (next, funcErr) := emitFunc offset payload (response plan payload.length)
  let (endOffset, offsets, sticky) := emitFuncOffsets 4 offset [payload, []] prior.toNat
    (fun i => response (if i = 0 then plan else second) 4)
  return s!"{reportWriteError prior.toNat (response second 4).error} {wordErr}{wire bytes} {next},{funcErr}{wire payload} {endOffset},{sticky}{String.join (offsets.map wire)}"
