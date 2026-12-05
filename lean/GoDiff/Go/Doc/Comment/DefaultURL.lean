import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.DefaultURL

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun row => do
  let present :: baseLen :: pathLen :: recvLen :: raw := row |
    throw (IO.userError "expected receiver flag, base/path/receiver lengths, then bytes")
  let bytes ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let base := bytes.take baseLen.toNat
  let rest := bytes.drop baseLen.toNat
  let path := rest.take pathLen.toNat
  let rest := rest.drop pathLen.toNat
  let recv := rest.take recvLen.toNat
  let name := rest.drop recvLen.toNat
  let link := if present == 0 then none else some (LinkTarget.mk path recv name)
  return (defaultURL link base).elim "panic" fun result =>
    "ok" ++ String.join (result.map fun byte => " " ++ toString byte.toNat)
