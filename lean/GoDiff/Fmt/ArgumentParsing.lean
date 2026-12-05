import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ArgumentParsing

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let start :: stop :: arg :: i :: count :: flags :: kind :: number :: bytes := row
    | throw (IO.userError "expected fmt argument parsing input")
  let data := bytes.map Int.toNat
  let (num,isNum,next) := parseNum data start.toNat stop.toNat
  let (index,width,ok) := parseArgNumber data
  let (index2,next2,ok2,reordered,good) :=
    argNumber data arg.toNat i.toNat count.toNat (flags % 2 == 1) (flags / 2 == 1)
  let value := if kind == 0 then IntegerArgument.signed number
               else if kind == 1 then IntegerArgument.unsigned (number % 2^64).toNat
               else if kind == 2 then IntegerArgument.signed ((BitVec.ofInt 16 number).toInt)
               else IntegerArgument.other
  let (n,valid,newArg) := intFromArg [value] arg.toNat
  return s!"{tooLarge number}|{num},{isNum},{next}|{index},{width},{ok}|{index2},{next2},{ok2},{reordered},{good}|{n},{valid},{newArg}"
