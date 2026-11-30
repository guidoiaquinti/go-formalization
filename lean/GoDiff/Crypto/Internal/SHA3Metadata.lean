import GoLean.Crypto.Internal.SHA3Metadata
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.SHA3Metadata

private def wire (d : Digest) : String :=
  s!"{d.size},{d.rate},{d.separator}:" ++ String.intercalate "," (d.input.map toString)

private def digestWire : Except String (Digest × Bool) → String
  | .ok (d, alias) => s!"{alias}:{wire d}"
  | .error why => "panic:" ++ why

private def hashWire : Except String HashResult → String
  | .ok (.digest d alias) => s!"{alias}:{wire d}"
  | .ok .nilInterface => "nil"
  | .ok (.other id) => s!"same:{id}"
  | .error why => "panic:" ++ why

def main : IO Unit := runTuple fun row => do
  let mode :: kind :: callback :: input := row
    | throw (IO.userError "expected SHA3 metadata fixture")
  let input := input.map Int.toNat
  let allStats := [new224,new256,new384,new512,newLegacyKeccak256,newLegacyKeccak512,
    publicNew224,publicNew256,publicNew384,publicNew512].map wire
  let original := match mode.toNat with
    | 1 => { new224 with input }
    | 2 => { new256 with input }
    | 3 => { new384 with input }
    | 4 => { new512 with input }
    | _ => {}
  let size := publicSize original
  let block := publicBlockSize original
  let linked : Option Digest := if kind == 1 then none else some original
  let raw := publicInit original
  let native := [wire raw, s!"{size.1}:{wire size.2}", s!"{block.1}:{wire block.2}",
    wire (publicReset original), digestWire (publicUnwrap linked), wire (digestReset raw),
    s!"{(digestClone raw).2}:{wire (digestClone raw).1}", s!"{digestSize raw},{digestBlockSize raw}"]
  let h := match kind with
    | 0 | 1 => Hash.sha3 linked
    | 2 => .nilInterface
    | _ => .other kind.toNat
  let constructor := fun () => if callback == 1 then .error "callback"
    else if callback == 2 then .error "nil" else .ok h
  let forwarded := [digestWire (linkedUnwrap linked), hashWire (unwrap h),
    hashWire (unwrapNew constructor ()), hashWire (unwrapNew constructor ())]
  return String.intercalate "|" (allStats ++ native) ++ "#" ++ String.intercalate "|" forwarded
