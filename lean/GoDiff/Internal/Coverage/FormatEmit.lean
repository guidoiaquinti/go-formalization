import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.FormatEmit

open GoLean.Internal.Coverage.Cformat

private def readFunctions : Nat → List Int → List FunctionKey × List Int
  | n + 1, file :: name :: literal :: tail =>
    let (others, rest) := readFunctions n tail
    (⟨file.toNat, name.toNat, literal != 0⟩ :: others, rest)
  | _, tail => ([], tail)

private def readUnits : Nat → List Int → List (UnitKey × BitVec 32) × List Int
  | n + 1, id :: sl :: el :: sc :: ec :: statements :: parent :: hits :: tail =>
    let (others, rest) := readUnits n tail
    let key : UnitKey := ⟨id.toNat, sl.toNat, el.toNat, sc.toNat, ec.toNat, statements.toNat, parent.toNat⟩
    ((key, BitVec.ofInt 32 hits) :: others, rest)
  | _, tail => ([], tail)

private def readPackages : Nat → List Int → List (Nat × Package)
  | n + 1, name :: numFuncs :: numUnits :: tail =>
    let (functions, rest) := readFunctions numFuncs.toNat tail
    let (units, rest) := readUnits numUnits.toNat rest
    (name.toNat, ⟨functions, units⟩) :: readPackages n rest
  | _, _ => []

private def escape (value : String) : String :=
  (value.replace "\t" "<T>").replace "\n" "<N>"

def main : IO Unit := runTuple fun row => do
  let mode :: note :: aggregate :: withSuffix :: names :: pkgs :: data := row
    | throw (IO.userError "expected formatter snapshot and output parameters")
  let selection := (data.take names.toNat).map Int.toNat
  let state : Formatter := ⟨mode.toNat, 0, readPackages pkgs.toNat (data.drop names.toNat)⟩
  let textual := (emitTextual state selection).elim "panic" escape
  let percent := escape (emitPercent state selection (if withSuffix != 0 then " in sample" else "")
    (note != 0) (aggregate != 0))
  let funcs := (emitFuncs state).elim "panic" (String.intercalate " ")
  return s!"[{textual}] [{percent}] [{funcs}]"
