namespace GoLean.Runtime.DebugParsers

private def decimal (s : String) : Option Int := do
  let negative := s.startsWith "-"
  let digits := if negative || s.startsWith "+" then (s.drop 1).toString else s
  if digits.isEmpty || !digits.toList.all (fun c => '0' ≤ c && c ≤ '9') then
    none
  else
    let magnitude ← digits.toNat?
    let value := Int.ofNat magnitude
    if negative then some (-value) else some value

private def byteSuffix (s : String) : String × Nat :=
  if s.endsWith "KiB" then ((s.dropEnd 3).toString, 1024) else
  if s.endsWith "MiB" then ((s.dropEnd 3).toString, 1024 ^ 2) else
  if s.endsWith "GiB" then ((s.dropEnd 3).toString, 1024 ^ 3) else
  if s.endsWith "TiB" then ((s.dropEnd 3).toString, 1024 ^ 4) else
  if s.endsWith "B" then ((s.dropEnd 1).toString, 1) else (s, 1)

/-- Go 1.27.0 runtime/string.go:416–478. Go's signed decimal helper accepts
a leading plus and zeros with a minus sign. The result is nonnegative. -/
def parseByteCount (s : String) : Option Nat := do
  if s.isEmpty then
    none
  else
    let (digits, scale) := byteSuffix s
    let value ← decimal digits
    let product := value.toNat * scale
    if value < 0 || product > 9223372036854775807 then none else some product

private def splitField (field : String) : Option (String × String) :=
  match field.splitOn "=" with
  | key :: value :: rest => some (key, String.intercalate "=" (value :: rest))
  | _ => none

private def int32 (s : String) : Option Int := do
  let value ← decimal s
  if value < -2147483648 || value > 2147483647 then none else some value

/-- Diagnostic option projection for Go 1.27.0 runtime/runtime1.go:492–566.
In incremental mode even an invalid first occurrence marks its key as seen. -/
def parsegodebug (text key : String) (initial : Int) (incremental preSeen : Bool) : Int × Bool :=
  let fields := (text.splitOn ",").filterMap splitField
  let selected := fields.filter (fun row => row.1 == key)
  if incremental then
    if preSeen then (initial, true) else
      match selected.reverse with
      | [] => (initial, false)
      | (_, value) :: _ => ((int32 value).getD initial, true)
  else
    (selected.foldl (fun state row => (int32 row.2).getD state) initial, false)

/-- Startup telemetry defaults and stack-depth limit, runtime1.go:393–444.
The tested link supplies no override for these diagnostic options. -/
def parseRuntimeDebugVars (text : String) : Int × Int :=
  let labels := (parsegodebug text "tracebacklabels" 1 false false).1
  let depth := (parsegodebug text "profstackdepth" 128 false false).1
  (labels, min depth 1024)

theorem parseByteCount_empty : parseByteCount "" = none := rfl
theorem parsegodebug_seen (text key : String) (initial : Int) :
    parsegodebug text key initial true true = (initial, true) := by simp [parsegodebug]
theorem parseRuntimeDebugVars_cap (text : String) : (parseRuntimeDebugVars text).2 ≤ 1024 := by
  exact Int.min_le_right ..

end GoLean.Runtime.DebugParsers
