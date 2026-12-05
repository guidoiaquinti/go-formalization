import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.BlockViews

open GoLean.Archive.Tar

private def bytesText (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let offset :: base :: step :: width :: initial :: prior :: payload := row
    | throw (IO.userError "expected block and string profile")
  let bytes := (List.range 512).map fun i => (base.toNat + i * step.toNat) % 256
  let index := offset.toNat
  let viewText := fun (view : BlockView) =>
    let data := (bytes.drop view.start).take view.length
    let before := data[index]!
    let after := bytes.set (view.start + index) (255 - before)
    s!"{view.length} {before} {after[index]!}"
  let views := [blockToV7 bytes, blockToGNU bytes, blockToSTAR bytes, blockToUSTAR bytes, blockToSparse bytes]
  let rendered := views.map viewText
  let reset := blockReset bytes
  let source := payload.map Int.toNat
  let field := formatStringField (List.replicate width.toNat initial.toNat) source prior.toNat
  return s!"{String.intercalate " | " rendered} | {reset.length} {reset.foldl (· + ·) 0} | {field.errorState}:{bytesText field.bytes} | [{bytesText (parseString source)}]"
