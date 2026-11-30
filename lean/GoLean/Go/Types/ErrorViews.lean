namespace GoLean.Go.Types.ErrorViews

structure Position where
  filename : String
  line : Int
  column : Int

/-- go/token.Position.String, observed after FileSet.Position resolves Pos. -/
def positionString (p : Position) : String :=
  let name := p.filename
  let location :=
    if p.line > 0 then
      (if name.isEmpty then "" else name ++ ":") ++ toString p.line ++
        (if p.column == 0 then "" else ":" ++ toString p.column)
    else name
  if location.isEmpty then "-" else location

/-- go/types/api.go:69. Position resolution is supplied by the caller. -/
def errorString (p : Option Position) (message : String) : Option String :=
  p.map fun position => positionString position ++ ": " ++ message

structure ErrorValue where
  identity : Nat
  message : Option String

structure ArgumentError where
  index : Int
  cause : Option ErrorValue

/-- go/types/api.go:79. None denotes a panic, including in the delegated method. -/
def argumentString (e : Option ArgumentError) : Option String :=
  e.bind fun arg => arg.cause.bind ErrorValue.message

/-- go/types/api.go:80. The outer Option denotes the receiver, the inner
    Option denotes whether the returned error interface is nil. -/
def unwrap (e : Option ArgumentError) : Option (Option ErrorValue) :=
  e.map ArgumentError.cause

theorem errorString_invalid (message : String) :
    errorString (some ⟨"", 0, 0⟩) message = some ("-: " ++ message) := rfl

theorem errorString_columnless (message : String) :
    errorString (some ⟨"mapped.go", 70, 0⟩) message = some ("mapped.go:70: " ++ message) := rfl

theorem argumentString_forwards (i : Int) (identity : Nat) (message : Option String) :
    argumentString (some ⟨i, some ⟨identity, message⟩⟩) = message := rfl

theorem unwrap_forwards (i : Int) (cause : Option ErrorValue) :
    unwrap (some ⟨i, cause⟩) = some cause := rfl

end GoLean.Go.Types.ErrorViews
