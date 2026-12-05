import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileBase

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let present :: base :: size :: name := row | throw (IO.userError "expected file observations")
  let file : Option FileView :=
    if present = 0 then none else some ⟨name.map Int.toNat, base, size⟩
  let baseView := (fileBase file).map toString |>.getD "panic"
  let sizeView := (fileSize file).map toString |>.getD "panic"
  let nameView := (fileName file).map (fun xs => String.intercalate "," (xs.map toString))
  return s!"{baseView} {sizeView} [{nameView.getD "panic"}]"
