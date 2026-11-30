import GoLean.Html.Template.LiteralMarkup

namespace GoLean.Html.Template.ScriptStrings

open LiteralMarkup (Bytes Replacement Value)

private def unicode (r : Nat) : Bytes :=
  [92,117] ++ GoLean.Strconv.QuoteRune.hexDigits 4 r

private def low (r : Nat) : Bytes :=
  match r with
  | 9 => [92,116]
  | 10 => [92,110]
  | 12 => [92,102]
  | 13 => [92,114]
  | _ => unicode r

def scriptTable (mode : Nat) : Replacement :=
  let basic := [34,38,39,43,60,62].map fun b => (b,unicode b)
  let ordinary := (47,[92,47]) :: basic
  let regular := [36,40,41,42,45,46,63,91,92,93,94,123,124,125].map fun b => (b,[92,b])
  if mode == 3 then ⟨126,ordinary ++ regular⟩
  else
    let normal := (96,unicode 96) :: ordinary
    if mode == 1 then ⟨97,normal⟩
    else
      let escaped := (92,[92,92]) :: normal
      if mode == 2 then ⟨126,escaped ++ ([36,123,125].map fun b => (b,unicode b))⟩
      else ⟨97,escaped⟩

private def replacement (table : Replacement) (r : Nat) : Option Bytes :=
  if r < 32 then some (low r)
  else
    let fromTable :=
      if r < table.size then (table.entries.find? fun x => x.1 == r).map Prod.snd
      else none
    match fromTable.filter (! ·.isEmpty) with
    | some out => some out
    | none => if r == 0x2028 || r == 0x2029 then some (unicode r) else none

private def loop (table : Replacement) : Nat → Bytes → Bytes
  | 0, data => data
  | _+1, [] => []
  | fuel+1, data =>
    let (r,width) := GoLean.Unicode.Utf8.decodeRuneInString data
    (replacement table r).getD (data.take width) ++ loop table fuel (data.drop width)

/-- Go 1.27.0 html/template/js.go:286. Low controls have priority over the
supplied table, followed by the Unicode line and paragraph separators. -/
def replace (data : Bytes) (table : Replacement) : Bytes := loop table data.length data

/-- Go 1.27.0 html/template/js.go:254. JSStr preserves existing backslashes. -/
def jsStrEscaper (value : Value) : Bytes :=
  replace value.data (scriptTable (if value.kind == 5 then 1 else 0))

/-- Go 1.27.0 html/template/js.go:262. -/
def jsTmplLitEscaper (value : Value) : Bytes := replace value.data (scriptTable 2)

/-- Go 1.27.0 html/template/js.go:271. An empty pattern becomes a
noncapturing empty group to avoid the line-comment spelling. -/
def jsRegexpEscaper (value : Value) : Bytes :=
  let escaped := replace value.data (scriptTable 3)
  if escaped.isEmpty then [40,63,58,41] else escaped

theorem replace_controlPriority :
    replace [0] ⟨1,[(0,[88])]⟩ = [92,117,48,48,48,48] := rfl

theorem jsStrEscaper_existingEscape :
    jsStrEscaper ⟨[92,110],5⟩ = [92,110] := rfl

theorem jsTmplLitEscaper_dollar :
    jsTmplLitEscaper ⟨[36],0⟩ = [92,117,48,48,50,52] := rfl

theorem jsRegexpEscaper_empty (kind : Nat) :
    jsRegexpEscaper ⟨[],kind⟩ = [40,63,58,41] := rfl

end GoLean.Html.Template.ScriptStrings
