import GoLean.Fmt.StringDispatch
import GoLean.Fmt.ArgumentDiagnostics

namespace GoLean.Fmt

structure PrintMethods where
  formatter : Bool
  goStringer : Bool
  error : Bool
  stringer : Bool
  typeName : String

/-- Go 1.27.0 fmt/print.go:614–672. Method bodies are fixed observable
responses supplied by the comparison fixture. Returns handled status and bytes. -/
def ppHandleMethods (methods : PrintMethods) (verb : Char) (erroring wrap sharpV : Bool) :
    Bool × List Nat :=
  let bytes := fun s : String => s.toUTF8.data.toList.map UInt8.toNat
  let opts : TextOptions := ⟨none, none, false, false⟩
  let render := fun text => ppFmtString opts (if verb == 'w' then 'v' else verb)
    false false false sharpV (bytes text)
  if erroring then (false, [])
  else if verb == 'w' && (!methods.error || !wrap) then
    (true, (ppBadVerb [] 119 (some (methods.typeName, [49])) none).1)
  else
    let effective := if verb == 'w' then 'v' else verb
    if methods.formatter then (true, bytes ("fmt:" ++ String.singleton effective))
    else if sharpV then
      if methods.goStringer then (true, bytes "gos") else (false, [])
    else if ['v', 's', 'x', 'X', 'q'].contains effective then
      if methods.error then (true, render "err")
      else if methods.stringer then (true, render "str")
      else (false, [])
    else (false, [])

theorem ppHandleMethods_suppressed (methods : PrintMethods) (verb : Char) (wrap sharpV : Bool) :
    ppHandleMethods methods verb true wrap sharpV = (false, []) := rfl

end GoLean.Fmt
