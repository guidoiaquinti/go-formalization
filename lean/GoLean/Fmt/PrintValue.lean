import GoLean.Fmt.BytesDispatch

namespace GoLean.Fmt

inductive ReflectedPrintValue where
  | invalid
  | integer (value : Int)
  | string (text : String)
  | sequence (name : String) (values : Option (List ReflectedPrintValue))
  | map (name : String) (values : Option (List (String × ReflectedPrintValue)))
  | struct (name : String) (fields : List (String × ReflectedPrintValue))
  | interface (name : String) (value : Option ReflectedPrintValue)
  | byteArray (name : String) (bytes : List Nat)
  | topPointer (value : ReflectedPrintValue)
  | nilPointer (name : String)

private def valueBytes (text : String) : List Nat :=
  text.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 fmt/print.go:756–902, projected to the sampled reflected
value kinds. Map entries arrive in the order supplied by fmtsort. -/
def ppPrintValue (verb : Char) (plus sharp : Bool) (value : ReflectedPrintValue)
    (depth : Nat) : Nat → List Nat
  | 0 => []
  | fuel+1 =>
    let nested := fun v => ppPrintValue verb plus sharp v (depth+1) fuel
    let join := fun parts : List (List Nat) =>
      (parts.intersperse (if sharp then [44,32] else [32])).flatten
    let compound := fun name openByte closeByte parts =>
      (if sharp then valueBytes name ++ [123] else [openByte]) ++
        join parts ++ [if sharp then 125 else closeByte]
    match value with
    | .invalid => valueBytes (if depth == 0 then "<invalid reflect.Value>" else "<nil>")
    | .integer n => valueBytes (toString n)
    | .string text =>
      ppFmtString ⟨none, none, false, false⟩ verb false false false sharp (valueBytes text)
    | .sequence name values =>
      if sharp && values.isNone then valueBytes (name ++ "(nil)")
      else compound name 91 93 ((values.getD []).map nested)
    | .map name entries =>
      if sharp && entries.isNone then valueBytes (name ++ "(nil)")
      else
        let body := (entries.getD []).map fun (key, v) =>
          nested (.string key) ++ [58] ++ nested v
        (if sharp then valueBytes name ++ [123] else valueBytes "map[") ++
          join body ++ [if sharp then 125 else 93]
    | .struct name fields =>
      compound name 123 125 (fields.map fun (field, v) =>
        (if plus || sharp then valueBytes field ++ [58] else []) ++ nested v)
    | .interface name content =>
      match content with
      | some v => nested v
      | none => valueBytes (if sharp then name ++ "(nil)" else "<nil>")
    | .byteArray name data =>
      if ['s','q','x','X'].contains verb then
        ppFmtBytes ⟨none, none, false, false⟩ verb false false false sharp (some data) name
      else compound name 91 93 (data.map fun b =>
        if sharp then
          (ppFmt0x64 ⟨none, none, false, false⟩ false false false true (UInt64.ofNat b)).1
        else valueBytes (toString b))
    | .topPointer v => [38] ++ nested v
    | .nilPointer name => valueBytes (if sharp then "(" ++ name ++ ")(nil)" else "<nil>")

theorem ppPrintValue_invalid_root (verb : Char) (plus sharp : Bool) :
    ppPrintValue verb plus sharp .invalid 0 1 = valueBytes "<invalid reflect.Value>" := rfl

end GoLean.Fmt
