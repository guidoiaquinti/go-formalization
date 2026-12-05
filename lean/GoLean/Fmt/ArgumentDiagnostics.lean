import GoLean.Fmt.BufferWrite

namespace GoLean.Fmt

private def diagnosticSuffix (text : String) : List Nat :=
  text.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 fmt/print.go:995–999. -/
def ppBadArgNum (buffer : List Nat) (verb : Int) : List Nat :=
  bufferWriteRune (buffer ++ [37, 33]) verb ++ diagnosticSuffix "(BADINDEX)"

/-- Go 1.27.0 fmt/print.go:1001–1005. -/
def ppMissingArg (buffer : List Nat) (verb : Int) : List Nat :=
  bufferWriteRune (buffer ++ [37, 33]) verb ++ diagnosticSuffix "(MISSING)"

/-- Go 1.27.0 fmt/print.go:364–372. A present name is the reflection
type string, including for a valid nil pointer or interface. -/
def ppUnknownType (buffer : List Nat) (typeName : Option String) : List Nat :=
  buffer ++ match typeName with
    | none => diagnosticSuffix "<nil>"
    | some name => [63] ++ diagnosticSuffix name ++ [63]

theorem ppUnknownType_missing (buffer : List Nat) :
    ppUnknownType buffer none = buffer ++ [60, 110, 105, 108, 62] := rfl

/-- Go 1.27.0 fmt/print.go:374–392. Argument descriptions supply the
type and the default rendering while method handling is suppressed. -/
def ppBadVerb (buffer : List Nat) (verb : Int)
    (arg reflected : Option (String × List Nat)) : List Nat × Bool :=
  let encoded := bufferWriteRune (buffer ++ [37, 33]) verb ++ [40]
  let body := match arg.orElse (fun _ => reflected) with
    | none => diagnosticSuffix "<nil>"
    | some (name, value) => diagnosticSuffix name ++ [61] ++ value
  (encoded ++ body ++ [41], false)

theorem ppBadVerb_prefers_arg (buffer value : List Nat) (verb : Int) (name : String)
    (reflected : Option (String × List Nat)) :
    ppBadVerb buffer verb (some (name, value)) reflected =
      ppBadVerb buffer verb (some (name, value)) none := rfl

/-- Go 1.27.0 fmt/print.go:580–612. The panic payload is provided as
its default rendering. The final fields report rethrow, panicking, width,
and precision. Flags are restored after rendering an ordinary panic. -/
def ppCatchPanic (buffer : List Nat) (verb : Int) (method : String)
    (payload : Option (List Nat)) (nilPointer panicking : Bool) (width precision : Int) :
    List Nat × Bool × Bool × Int × Int :=
  match payload with
  | none => (buffer, false, panicking, width, precision)
  | some text =>
    if nilPointer then (buffer ++ diagnosticSuffix "<nil>", false, panicking, width, precision)
    else if panicking then (buffer, true, true, width, precision)
    else
      (bufferWriteRune (buffer ++ [37, 33]) verb ++
        diagnosticSuffix ("(PANIC=" ++ method ++ " method: ") ++ text ++ [41],
        false, false, 0, 0)

theorem ppCatchPanic_rethrows (buffer payload : List Nat) (verb width precision : Int)
    (method : String) :
    ppCatchPanic buffer verb method (some payload) false true width precision =
      (buffer, true, true, width, precision) := rfl

theorem ppBadArgNum_keeps_buffer (buffer : List Nat) (verb : Int) :
    (ppBadArgNum buffer verb).take buffer.length = buffer := by
  simp [ppBadArgNum, bufferWriteRune, GoLean.Unicode.Utf8.appendRune, List.append_assoc]

theorem ppMissingArg_keeps_buffer (buffer : List Nat) (verb : Int) :
    (ppMissingArg buffer verb).take buffer.length = buffer := by
  simp [ppMissingArg, bufferWriteRune, GoLean.Unicode.Utf8.appendRune, List.append_assoc]

theorem ppBadArgNum_output (buffer : List Nat) (verb : Int) :
    ppBadArgNum buffer verb = buffer ++ [37, 33] ++ bufferWriteRune [] verb ++
      diagnosticSuffix "(BADINDEX)" := rfl

theorem ppMissingArg_output (buffer : List Nat) (verb : Int) :
    ppMissingArg buffer verb = buffer ++ [37, 33] ++ bufferWriteRune [] verb ++
      diagnosticSuffix "(MISSING)" := rfl

theorem ppUnknownType_named (buffer : List Nat) (name : String) :
    ppUnknownType buffer (some name) = buffer ++ [63] ++
      (diagnosticSuffix name ++ [63]) := by
  simp [ppUnknownType, List.append_assoc]

theorem ppBadVerb_output (buffer : List Nat) (verb : Int)
    (arg reflected : Option (String × List Nat)) :
    ppBadVerb buffer verb arg reflected =
      (buffer ++ [37, 33] ++ bufferWriteRune [] verb ++ [40] ++
        (match arg, reflected with
         | some (name, value), _ | none, some (name, value) =>
           diagnosticSuffix name ++ [61] ++ value
         | none, none => diagnosticSuffix "<nil>") ++ [41], false) := by
  cases arg <;> cases reflected <;> rfl

theorem ppCatchPanic_no_payload (buffer : List Nat) (verb width precision : Int)
    (method : String) (nilPointer panicking : Bool) :
    ppCatchPanic buffer verb method none nilPointer panicking width precision =
      (buffer, false, panicking, width, precision) := rfl

theorem ppCatchPanic_nil_pointer (buffer payload : List Nat) (verb width precision : Int)
    (method : String) (panicking : Bool) :
    ppCatchPanic buffer verb method (some payload) true panicking width precision =
      (buffer ++ diagnosticSuffix "<nil>", false, panicking, width, precision) := rfl

theorem ppCatchPanic_ordinary (buffer payload : List Nat) (verb width precision : Int)
    (method : String) :
    ppCatchPanic buffer verb method (some payload) false false width precision =
      (buffer ++ [37, 33] ++ bufferWriteRune [] verb ++
        diagnosticSuffix ("(PANIC=" ++ method ++ " method: ") ++
        payload ++ [41], false, false, 0, 0) := rfl

end GoLean.Fmt
