import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileEndDisplay

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let base :: size :: nameTag :: line :: offsets := row
    | throw (IO.userError "expected file and line fixture")
  if nameTag < 0 then
    return s!"{(fileEnd none).map toString |>.getD "panic"} {if (fileString none).isNone then "panic" else "unexpected"} skip"
  let names := [[], [97, 46, 103, 111], [255, 0, 40, 41]]
  let file := some ⟨names[nameTag.toNat]?.getD [], base, size⟩
  let ending := (fileEnd file).map toString |>.getD "panic"
  let display := (fileString file).map (fun xs => String.intercalate "," (xs.map toString)) |>.getD "panic"
  let selected := match fileLineStart base offsets line with
    | .ok pos => toString pos
    | .error problem => problem
  return s!"{ending} {display} {selected}"
