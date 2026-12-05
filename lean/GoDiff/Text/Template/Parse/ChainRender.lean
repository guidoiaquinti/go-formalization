import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ChainRender

open GoLean.Text.Template.Parse

private def fieldList : List Int → List (List Nat)
  | [] => []
  | size :: row => (row.take size.toNat).map Int.toNat :: fieldList (row.drop size.toNat)
termination_by row => row.length
decreasing_by simp; omega

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let receiver :: builder :: mode :: fails :: initialSize :: payloadSize :: data := row
    | throw (IO.userError "expected chain rendering profile")
  let initial := (data.take initialSize.toNat).map Int.toNat
  let afterInitial := data.drop initialSize.toNat
  let payload := (afterInitial.take payloadSize.toNat).map Int.toNat
  let fields := fieldList (afterInitial.drop payloadSize.toNat)
  let child : ChainChildWrite := fun buffer =>
    if mode == 0 || mode == 3 then (false, buffer)
    else if payload.isEmpty then (fails == 0, buffer)
    else match buffer with
      | none => (false, none)
      | some bytes => (fails == 0, some (bytes ++ payload))
  let node := if receiver == 0 then none else some ⟨mode == 2 || mode == 3, fields, child⟩
  let (ok, final) := chainWriteTo node (if builder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (chainString node).elim "panic" byteWire
  return written ++ "~" ++ rendered
