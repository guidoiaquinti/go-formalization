import GoLean.Encoding.Binary.ReflectSize
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Binary

private def parseLayout (fuel : Nat) (tokens : List Int) : Option (Layout × List Int) :=
  match fuel, tokens with
  | 0, _ | _, [] => none
  | k+1, tag :: rest =>
    match tag with
    | 0 => some (.invalid, rest)
    | 1 => some (.unsupported, rest)
    | 2 => some (.typedScalar .bool, rest)
    | 3 => some (.typedScalar .int16, rest)
    | 4 => some (.typedScalar .uint32, rest)
    | 5 => some (.typedScalar .int64, rest)
    | 6 => some (.typedScalar .complex128, rest)
    | 7 => some (.structEmpty, rest)
    | 8 => do
      let (field, rest) ← parseLayout k rest
      let (fields, tail) ← parseLayout k rest
      some (.structField field fields, tail)
    | 9 | 10 | 11 =>
      match rest with
      | [] => none
      | n :: rest => do
        let (child, tail) ← parseLayout k rest
        let layout := if tag == 9 then Layout.array n.toNat child
          else if tag == 10 then Layout.slice n.toNat child
          else Layout.pointer (n != 0) child
        some (layout, tail)
    | 12 => some (.typedScalar .int8, rest)
    | 13 => some (.typedScalar .uint8, rest)
    | 14 => some (.typedScalar .uint16, rest)
    | 15 => some (.typedScalar .int32, rest)
    | 16 => some (.typedScalar .uint32, rest)
    | 17 => some (.typedScalar .uint64, rest)
    | 18 => some (.typedScalar .float32, rest)
    | 19 => some (.typedScalar .float64, rest)
    | 20 => some (.typedScalar .complex64, rest)
    | 21 | 22 => some (.unsupported, rest)
    | _ => none

private def wire (size : Option Nat) : String :=
  (size.map toString).getD "-1"

def main : IO Unit := runTuple fun row => do
  let some (layout, []) := parseLayout row.length row |
    throw (IO.userError "invalid layout")
  let byType := match sizeof layout with
    | .error _ => "panic"
    | .ok size => wire size
  return s!"{byType}:{wire (dataSize layout)}:{wire (binarySize layout)}"
