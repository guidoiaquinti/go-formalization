import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.PrintArg

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [kind, verb, word, sharp, native] := row
    | throw (IO.userError "expected fmt argument dispatch input")
  let bits ← wordInput 64 word
  let signed := fun width : Nat => UInt64.ofNat ((word.bmod (2^width)) % (2^64)).toNat
  let unsigned := fun width : Nat => UInt64.ofNat (word.toNat % 2^width)
  let bits64 := UInt64.ofNat word.toNat
  let (value, name) : PrintArgValue × String := match kind.toNat with
    | 0 => (.absent, "")
    | 1 => (.boolean (word != 0), "bool")
    | 2 => (.integer (signed native.toNat) true, "int")
    | 3 => (.integer (signed 8) true, "int8")
    | 4 => (.integer (signed 16) true, "int16")
    | 5 => (.integer (signed 32) true, "int32")
    | 6 => (.integer (signed 64) true, "int64")
    | 7 => (.integer (unsigned native.toNat) false, "uint")
    | 8 => (.integer (unsigned 8) false, "uint8")
    | 9 => (.integer (unsigned 16) false, "uint16")
    | 10 => (.integer (unsigned 32) false, "uint32")
    | 11 => (.integer bits64 false, "uint64")
    | 12 => (.integer (unsigned native.toNat) false, "uintptr")
    | 13 => (.float bits 32, "float32")
    | 14 => (.float bits 64, "float64")
    | 15 => (.complex bits 0 32, "complex64")
    | 16 => (.complex bits 0 64, "complex128")
    | 17 => (.string [195, 169, 255], "string")
    | 18 => (.bytes none, "[]uint8")
    | _ => (.pointer 0, "*int")
  let text := ppPrintArg value name (Char.ofNat verb.toNat) (sharp != 0)
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList ((58 :: text).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
