import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.SectionIndex

def main : IO Unit := runTuple fun row => do
  let [value] := row | throw (IO.userError "expected one section index")
  return GoLean.Debug.ELF.sectionIndexString value ++ "|" ++
    GoLean.Debug.ELF.sectionIndexGoString value
