import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.PackagePrinter

open GoLean.Go.Doc

private def receiver (category : Int) : Option Nat :=
  if category == 0 then none else some category.toNat

private def wire (config : PrinterConfig) : String :=
  s!"{config.headingLevel} {config.hasHeadingID} {config.hasDocLinkURL} {config.docLinkBaseURL.length} {config.textPrefix.length} {config.textCodePrefix.length} {config.textWidth}"

def main : IO Unit := runTuple fun row => do
  let [first, second] := row | throw (IO.userError "expected two receiver categories")
  let a := packagePrinter (receiver first) 0
  let b := packagePrinter (receiver second) a.2
  let c := packagePrinter (receiver first) b.2
  let distinct := a.1.identity != b.1.identity && a.1.identity != c.1.identity &&
    b.1.identity != c.1.identity
  return s!"{distinct} | {wire a.1.config} | {wire b.1.config} | {wire c.1.config}"
