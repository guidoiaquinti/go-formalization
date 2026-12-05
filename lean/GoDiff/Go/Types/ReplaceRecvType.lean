import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ReplaceRecvType

open GoLean.Go.Types.ReplaceRecvType

private def decode : List Int → IO (List Method)
  | [] => pure []
  | funcID :: funcOrigin :: sigID :: shape :: recvID :: recvOrigin :: recvType :: rest => do
    let func := ⟨some funcID.toNat, ⟨[], sigID.toNat,
      if funcOrigin < 0 then none else some funcOrigin.toNat⟩⟩
    let recv := if recvID < 0 then none else some ⟨some recvID.toNat,
      ⟨[], recvType.toNat, if recvOrigin < 0 then none else some recvOrigin.toNat⟩⟩
    return ⟨func, recv, shape.toNat⟩ :: (← decode rest)
  | _ => throw (IO.userError "incomplete method metadata")

private def render (method : Method) : String :=
  let funcOrigin := method.func.value.origin.map toString |>.getD "-"
  let recv := match method.recv with
    | none => "-,-,-"
    | some receiver =>
      let origin := receiver.value.origin.map toString |>.getD "-"
      s!"{receiver.identity.getD 0},{origin},{receiver.value.typeIdentity}"
  s!"{method.func.identity.getD 0},{funcOrigin},{method.func.value.typeIdentity},{method.signatureShape},{recv}"

def main : IO Unit := runTuple fun row => do
  let old :: replacement :: rest := row | throw (IO.userError "missing old and new receiver types")
  let methods ← decode rest
  let (copied, result) := replaceRecvType methods old.toNat replacement.toNat
  return s!"{copied}:" ++ String.intercalate ";" (result.map render)
