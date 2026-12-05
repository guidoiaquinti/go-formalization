import GoLean.Fmt.TextPadding

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/print.go:395–402. An unsupported verb uses the
badVerb diagnostic for a concrete bool or an absent diagnostic argument. -/
def ppFmtBool (opts : TextOptions) (value : Bool) (verb : Char) (hasArg : Bool) : List Nat :=
  let text := fmtBoolean opts value
  if verb == 't' || verb == 'v' then text
  else
    let start := "%!" ++ String.singleton verb ++ "("
    let prefixBytes := (start ++ if hasArg then "bool=" else "<nil>").toUTF8
    prefixBytes.data.toList.map UInt8.toNat ++ (if hasArg then text else []) ++ [41]

theorem ppFmtBool_default_verb (opts : TextOptions) (value hasArg : Bool) :
    ppFmtBool opts value 'v' hasArg = ppFmtBool opts value 't' hasArg :=
  rfl

end GoLean.Fmt
