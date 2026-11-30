import GoLean.Compiler.TypeProperties
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeProperties

private def mark (n : Int) : Marker :=
  if n == 0 then .memory else if n == 3 then .flags else .ordinary

private def resultKinds : Int → List Marker
  | 0 => []
  | 1 => [.memory]
  | 2 => [.ordinary]
  | 3 => [.memory,.ordinary]
  | 4 => [.ordinary,.memory]
  | 5 => [.ordinary,.ordinary]
  | 6 => [.memory,.memory,.ordinary]
  | _ => [.flags,.ordinary,.memory]

def main : IO Unit := runTuple fun row => do
  let [tag, rawKind, tupleSecond, results] := row |
    throw (IO.userError "expected selected type metadata")
  let special : Marker :=
    match tag with
    | 1 => .memory
    | 2 => .flags
    | 3 => .void
    | 11 => .untypedString
    | 12 => .untypedBool
    | _ => .ordinary
  let kind : Nat := match tag with
    | 9 => 35
    | 10 => 36
    | 11 => 27
    | 12 => 16
    | 13 => rawKind.toNat
    | _ => 34
  let t : TypeView := ⟨kind,special,mark tupleSecond,resultKinds results,tag == 8⟩
  let input := if tag == 0 then none else some t
  let fields := if input.isNone then List.replicate 7 "-" else
    [isMemory t,isFlags t,isVoid t,isTuple t,isResults t,isSIMD t,isPtrShaped t].map toString
  return String.intercalate "|" (fields ++ [toString (isUntyped input)])
