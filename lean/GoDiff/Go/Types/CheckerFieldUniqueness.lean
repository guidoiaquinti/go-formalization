import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerFieldUniqueness

open GoLean.Go.Types.CheckerFieldUniqueness

private def decode : List Int → Option (List Member)
  | [] => some []
  | kind :: name :: pkg :: position :: rest => do
    let tail ← decode rest
    let name := match kind with
      | 0 => Name.blank
      | 1 => .exported name.toNat
      | _ => .local name.toNat pkg.toNat
    return ⟨name, if position < 0 then none else some position.toNat⟩ :: tail
  | _ => none

def main : IO Unit := runTuple fun row => do
  let isStruct :: count :: rest := row | throw (IO.userError "incomplete field uniqueness profile")
  let some methods := decode (rest.take (4 * count.toNat)) | throw (IO.userError "invalid methods")
  let some fields := decode (rest.drop (4 * count.toNat)) | throw (IO.userError "invalid fields")
  return String.intercalate "," <| (checkerCheckFieldUniqueness (isStruct == 1) methods fields).map
    fun d => match d with
      | .method p => s!"M@{p.map toString |>.getD "-1"}"
      | .field p => s!"F@{p}"
