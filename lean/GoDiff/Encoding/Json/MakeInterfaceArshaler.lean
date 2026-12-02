import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeInterfaceArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [state, input, legacy, custom] := row | throw (IO.userError "expected interface profile")
  let current : InterfaceArshalerValue := match state with
    | 1 => .scalar "int" "7"
    | 2 => .pointer 1 true (some "7")
    | 3 => .pointer 2 true (some "7")
    | 4 => .pointer 1 false none
    | _ => .nil
  let decode : InterfaceArshalerValue → InterfaceArshalerValue × String := fun prepared =>
    if custom == 1 then (.scalar "int" "42", "custom")
    else match prepared with
    | .nil => if input == 1 then (.scalar "float64" "3", "ok") else (.scalar "string" "x", "ok")
    | .scalar typeName old =>
      if input == 1 then (.scalar typeName "3", "ok") else (.scalar typeName old, "type")
    | .pointer depth _ old =>
      if input == 1 then (.pointer depth true (some "3"), "ok")
      else (.pointer depth true (some (old.getD "0")), "type")
  let (value, status) := makeInterfaceArshaler (legacy == 1) (input == 0) current decode
  let payload := match value with
    | .nil => "nil"
    | .scalar typeName value => typeName ++ ":" ++ value
    | .pointer depth _ value => String.ofList (List.replicate depth '*') ++ "int:" ++ value.getD "nil"
  return payload ++ "|" ++ status
