import GoLean.Fmt.IntegerDispatch

namespace GoLean.Fmt

private def pointerText (text : String) : List Nat :=
  text.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 fmt/print.go:542–577. The address and type name are supplied
by the reflection boundary. The fallback uses the caller's diagnostic. -/
def ppFmtPointer (opts : TextOptions) (verb : Char) (plus space sharp sharpV : Bool)
    (address : Option UInt64) (typeName : String) (diagnostic : List Nat) : List Nat :=
  match address with
  | none => diagnostic
  | some addr =>
    let hex := fun leading => (ppFmt0x64 opts plus space sharp leading addr).1
    match verb with
    | 'v' =>
      if sharpV then
        pointerText ("(" ++ typeName ++ ")(") ++
          (if addr == 0 then pointerText "nil" else hex true) ++ [41]
      else if addr == 0 then padString opts (pointerText "<nil>") else hex (!sharp)
    | 'p' => hex (!sharp)
    | 'b' | 'o' | 'd' | 'x' | 'X' => ppFmtInteger opts verb false plus space sharp false addr
    | _ => diagnostic

theorem ppFmtPointer_sharp_nil (opts : TextOptions) (plus space sharp : Bool)
    (typeName : String) (diagnostic : List Nat) :
    ppFmtPointer opts 'v' plus space sharp true (some 0) typeName diagnostic =
      pointerText ("(" ++ typeName ++ ")(nil)") := by
  simp [ppFmtPointer, pointerText]
  rfl

end GoLean.Fmt
