import GoLean.Html.Template.Name
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let receiver : Option Template ← match row with
    | [0] => pure none
    | [1] => pure (some ⟨none⟩)
    | 2 :: name => do
      let bytes ← name.mapM fun byte => do
        let word ← wordInput 8 byte
        return UInt8.ofNat word.toNat
      pure (some ⟨some ⟨bytes⟩⟩)
    | _ => throw (IO.userError "invalid template state")
  return match templateName receiver with
    | none => "panic"
    | some name => String.intercalate " " ("name" :: name.map toString)
