namespace GoLean.Go.Types.InterfaceLayout

structure Fresh where
  checker : Option Nat
  complete : Bool
  cached : Bool
  implicit : Bool
  methodCount : Nat
  embeddedCount : Nat
  cleaners : List Nat

/-- Go 1.27.0 go/types/interface.go:77–83. -/
def newInterface (checker : Option Nat) (cleaners : List Nat) (freshIdentity : Nat) : Fresh :=
  ⟨checker, false, false, false, 0, 0,
    if checker.isSome then cleaners ++ [freshIdentity] else cleaners⟩

theorem newInterface_appends (checker identity : Nat) (cleaners : List Nat) :
    (newInterface (some checker) cleaners identity).cleaners = cleaners ++ [identity] := rfl

structure View where
  builtinComparable : Bool
  implicit : Bool
  explicitMethods : List String
  embedded : List String

/-- Go 1.27.0 go/types/interface.go:148 and typestring.go:215–252.
    Each explicit method and embedded type has a projected rendering. -/
def interfaceString (t : Option View) : Option String := do
  let v ← t
  if v.builtinComparable then return "interface{comparable}"
  else
    if v.implicit && v.explicitMethods.isEmpty then
      if let [single] := v.embedded then return single
    let annotation := if v.implicit then "/* implicit */ " else ""
    return annotation ++ "interface{" ++ String.intercalate "; " (v.explicitMethods ++ v.embedded) ++ "}"

theorem interfaceString_unwrap (text : String) :
    interfaceString (some ⟨false, true, [], [text]⟩) = some text := rfl

end GoLean.Go.Types.InterfaceLayout
