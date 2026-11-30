import GoLean.Html.Template.CSSLexical
import GoLean.Html.Template.MarkupTransitions

namespace GoLean.Html.Template

open ContextMetadata (Context)
open CSSLexical (decodeCSS isCSSSpace)
open MarkupTransitions (tURL)

/-- Go 1.27.0 html/template/transition.go:587–623. None denotes an
unsupported state. The error context projects ErrPartialEscape onto stateError. -/
def tCSSStr (c : Context) (bytes : List Nat) : Option (Context × Nat) :=
  match c.state.toNat with
  | 20 | 22 => some (scan (· == 34) c [] [] bytes)
  | 21 | 23 => some (scan (· == 39) c [] [] bytes)
  | 24 => some (scan (fun b => b == 41 || isCSSSpace b) c [] [] bytes)
  | _ => none
where
  scan (ends : Nat → Bool) (c : Context) (seen pending : List Nat) :
      List Nat → Context × Nat
    | [] =>
      let decoded := (decodeCSS pending.reverse).1
      ((tURL c decoded).context, seen.length - pending.length + decoded.length)
    | b :: rest =>
      if b == 92 then
        match rest with
        | [] => ({state := 27}, seen.length + 1)
        | next :: tail =>
          let consumed := next :: b :: seen
          let decoded := (decodeCSS consumed.reverse).1
          scan ends (tURL c decoded).context consumed [] tail
      else if ends b then ({c with state := 19}, seen.length + 1)
      else scan ends c (b :: seen) (b :: pending) rest

theorem tCSSStr_unfinishedEscape :
    tCSSStr {state := 20} [92] = some ({state := 27}, 1) := rfl

theorem tCSSStr_queryAtExhaustion :
    tCSSStr {state := 20} [63] = some ({state := 20, urlPart := 2}, 1) := rfl

theorem tCSSStr_closeBeforeURLUpdate :
    tCSSStr {state := 20} [63, 34] = some ({state := 19}, 2) := rfl

theorem tCSSStr_unquotedClose :
    tCSSStr {state := 24} [41, 63] = some ({state := 19}, 1) := rfl

end GoLean.Html.Template
