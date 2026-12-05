import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.PackageParser

open GoLean.Go.Doc

private def receiver (category : Int) : Option Nat :=
  if category == 0 then none else some category.toNat

private def probe (category : Nat) (method : ParserMethod) : Nat :=
  match method with
  | .lookupPackage => category
  | .lookupSym => if 2 ≤ category then category else 0

private def wire (parser : ParserAllocation) : String :=
  let packageResult := (invokeParser parser.lookupPackage probe).elim "panic" toString
  let symbolResult := (invokeParser parser.lookupSym probe).elim "panic" toString
  s!"{parser.words.isNone} {packageResult} {symbolResult}"

def main : IO Unit := runTuple fun row => do
  let [first, second] := row | throw (IO.userError "expected two receiver categories")
  let a := packageParser (receiver first) 0
  let b := packageParser (receiver second) a.2
  let c := packageParser (receiver first) b.2
  let distinct := a.1.identity != b.1.identity && a.1.identity != c.1.identity &&
    b.1.identity != c.1.identity
  return s!"{distinct} | {wire a.1} | {wire b.1} | {wire c.1}"
