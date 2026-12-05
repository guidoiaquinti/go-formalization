import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.Dynamic

open GoLean.Debug.ELF

private def result [ToString α] (r : Except String (List α)) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok xs => "[" ++ String.intercalate "," (xs.map (fun x => "#" ++ toString x)) ++ "]"

def main : IO Unit := runTuple fun row => do
  let wide :: little :: mode :: tag :: size :: bytes := row
    | throw (IO.userError "expected dynamic metadata profile")
  let payload := (bytes.take size.toNat).map Int.toNat
  let strings := (bytes.drop size.toNat).map Int.toNat
  let f : DynamicInput := {
    wide := wide == 1
    little := little == 1
    dynamic := if mode == 1 then none else if mode == 2 then some (.error "data") else some (.ok payload)
    strings := if mode == 4 then .error "link" else if mode == 5 then .error "data" else .ok strings
  }
  return s!"{result (fileDynString f tag.toNat)} | {result (fileDynValue f tag.toNat)} | {result (fileImportedLibraries f)}"
