import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.StreamWriterWrite

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let size :: count :: mode :: raw := row | throw (IO.userError "expected write fixture")
  let source ← raw.mapM (wordInput 8)
  unless source.length = size.toNat do throw (IO.userError "wrong source length")
  let stream := fun (dst src : List (BitVec 8)) =>
    if mode = 4 then .error 4 else .ok (dst.zipWith (fun d s => d ^^^ s ^^^ 0xa5) src)
  let writer := fun _ =>
    if mode = 3 then .error 3 else .ok (count, if mode = 0 then none else some (.underlying mode.toNat))
  let (reply, written) := streamWriterWrite source stream writer
  let status := match reply with
    | .error token => s!"panic:{token}"
    | .ok (n, none) => s!"{n}:nil"
    | .ok (n, some .shortWrite) => s!"{n}:short"
    | .ok (n, some (.underlying token)) => s!"{n}:error{token}"
  return status ++ "|" ++ (written.map (fun values =>
    String.intercalate "," (values.map (fun b => toString b.toNat)))).getD "-"
