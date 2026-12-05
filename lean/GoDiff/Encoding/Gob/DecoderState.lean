import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecoderState

open GoLean.Encoding.Gob

private def poolText (pool : DecoderPool) : String :=
  String.intercalate "," (pool.free.map toString)

private def step (state : DecoderPool × List String) (op : Int) : DecoderPool × List String :=
  let (pool, out) := state
  if op == 0 then
    let (id, next) := decoderNewDecoderState pool
    (next, out ++ [s!"{id}:{poolText next}"])
  else
    let next := decoderFreeDecoderState pool (op.toNat - 1)
    (next, out ++ [s!"-:{poolText next}"])

private def messages : List Int → List TypeMessage
  | id :: left :: rest => ⟨id,left.toNat⟩ :: messages rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: ops => return String.intercalate "|" (ops.foldl step (⟨[],0⟩,[])).2
  | 1 :: frames => return decoderDecodeTypeSequence (messages frames) false []
  | _ => throw (IO.userError "incomplete decoder state profile")
