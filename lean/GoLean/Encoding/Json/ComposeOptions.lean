import GoLean.Encoding.Json.Flags

namespace GoLean.Encoding.Json.ComposeOptions

open GoLean.Encoding.Json (Flags flagsGet flagsHas flagsJoin flagsSet)

abbrev Bytes := List Nat

structure Options where
  flags : Flags := ⟨0, 0⟩
  indent : Bytes := []
  prefixBytes : Bytes := []
  byteLimit : Int := 0
  depth : Int := 0
  marshaler : Nat := 0
  unmarshaler : Nat := 0
  format : Bytes := []

private def bit (n : Nat) : BitVec 64 := (1 : BitVec 64) <<< n

private def multiline := bit 11
private def indent := bit 14
private def indentPrefix := bit 15
private def byteLimit := bit 16
private def depthLimit := bit 17
private def stringifyNumbers := bit 18
private def marshalers := bit 25
private def unmarshalers := bit 26
private def stringTag := bit 27
private def formatTag := bit 28
private def formatSupported := bit 29

inductive Source where
  | missing
  | bools (bits : BitVec 64)
  | formatSupport (value : Bool)
  | indent (value : Bytes)
  | indentPrefix (value : Bytes)
  | byteLimit (value : Int)
  | depthLimit (value : Int)
  | structure (value : Option Options)
  | unknown

private def merge (dst src : Options) : Options :=
  { flags := flagsJoin dst.flags src.flags
    indent := if flagsHas src.flags indent then src.indent else dst.indent
    prefixBytes := if flagsHas src.flags indentPrefix then src.prefixBytes else dst.prefixBytes
    byteLimit := if flagsHas src.flags byteLimit then src.byteLimit else dst.byteLimit
    depth := if flagsHas src.flags depthLimit then src.depth else dst.depth
    marshaler := if flagsHas src.flags marshalers then src.marshaler else dst.marshaler
    unmarshaler := if flagsHas src.flags unmarshalers then src.unmarshaler else dst.unmarshaler
    format := if flagsHas src.flags formatTag then src.format else dst.format }

private def joinOne (dst : Options) : Source → Except String Options
  | .missing => .ok dst
  | .bools bits => .ok { dst with flags := flagsSet dst.flags bits }
  | .formatSupport on =>
    .ok { dst with flags := flagsSet dst.flags (formatSupported ||| (if on then 1 else 0)) }
  | .indent bytes =>
    .ok { dst with flags := flagsSet dst.flags (multiline ||| indent ||| 1), indent := bytes }
  | .indentPrefix bytes =>
    .ok { dst with flags := flagsSet dst.flags (multiline ||| indentPrefix ||| 1), prefixBytes := bytes }
  | .byteLimit value => .ok { dst with flags := flagsSet dst.flags (byteLimit ||| 1), byteLimit := value }
  | .depthLimit value => .ok { dst with flags := flagsSet dst.flags (depthLimit ||| 1), depth := value }
  | .structure (some src) => .ok (merge dst src)
  | .structure none => .error "nil"
  | .unknown => .error "unknown"

structure JoinResult where
  state : Option Options
  status : String

/-- Go 1.27.0 encoding/json/internal/jsonopts/options.go:127–181.
The first error retains the destination at that program point. -/
def join : Option Options → List Source → JoinResult
  | dst, [] => ⟨dst, "ok"⟩
  | dst, .missing :: rest => join dst rest
  | none, _ :: _ => ⟨none, "nil"⟩
  | some dst, src :: rest =>
    match joinOne dst src with
    | .ok next => join (some next) rest
    | .error failure => ⟨some dst, failure⟩

inductive Query where
  | bools (mask : BitVec 64)
  | formatSupport
  | indent
  | indentPrefix
  | byteLimit
  | depthLimit
  | unknown

inductive Reply where
  | boolean (value : Bool)
  | bytes (value : Bytes)
  | number (value : Int)

private def query (options : Options) : Query → Except String (Reply × Bool)
  | .bools mask =>
    let present := flagsHas options.flags mask
    if !present && mask == stringifyNumbers && flagsGet options.flags stringTag then
      .ok (.boolean true, true)
    else .ok (.boolean (flagsGet options.flags mask), present)
  | .formatSupport =>
    .ok (.boolean (flagsGet options.flags formatSupported), flagsHas options.flags formatSupported)
  | .indent =>
    let present := flagsHas options.flags indent
    .ok (.bytes (if present then options.indent else []), present)
  | .indentPrefix =>
    let present := flagsHas options.flags indentPrefix
    .ok (.bytes (if present then options.prefixBytes else []), present)
  | .byteLimit =>
    let present := flagsHas options.flags byteLimit
    .ok (.number (if present then options.byteLimit else 0), present)
  | .depthLimit =>
    let present := flagsHas options.flags depthLimit
    .ok (.number (if present then options.depth else 0), present)
  | .unknown => .error "unknown"

structure QueryResult where
  called : Bool
  outcome : Except String (Reply × Bool)

/-- Go 1.27.0 encoding/json/internal/jsonopts/options.go:74–122.
The setter has a matching generic result type. An unknown option uses
a rejecting option hook. -/
def getOption (options : Source) (setter : Except String Query) : QueryResult :=
  let collapsed : JoinResult := match options with
    | .structure source => ⟨source, "ok"⟩
    | source => join (some {}) [source]
  if collapsed.status != "ok" then ⟨false, .error collapsed.status⟩
  else
    match setter with
    | .error failure => ⟨true, .error failure⟩
    | .ok wanted =>
      match collapsed.state with
      | none => ⟨true, .error "nil"⟩
      | some current => ⟨true, query current wanted⟩

theorem join_preservesPriorWrites (before : Options) (limit : Int) :
    (join (some before) [.byteLimit limit, .structure none]).state.map Options.byteLimit = some limit ∧
      (join (some before) [.byteLimit limit, .structure none]).status = "nil" := ⟨rfl, rfl⟩

theorem getOption_stringTagFallback (options : Options)
    (unset : flagsHas options.flags stringifyNumbers = false)
    (tagged : flagsGet options.flags stringTag = true) :
    getOption (.structure (some options)) (.ok (.bools stringifyNumbers)) =
      ⟨true, .ok (.boolean true, true)⟩ := by
  simp [getOption, query, unset, tagged]

theorem getOption_badSourceBeforeSetter (setter : Except String Query) :
    getOption .unknown setter = ⟨false, .error "unknown"⟩ := rfl

end GoLean.Encoding.Json.ComposeOptions
