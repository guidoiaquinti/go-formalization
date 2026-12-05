namespace GoLean.Internal.Trace.Traceviewer

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0, src/internal/trace/traceviewer/http.go:274–276. -/
def rangeUrl (view : List Nat) (start stop : Int) : List Nat :=
  bytes "/trace?view=" ++ view ++ bytes s!"&start={start}&end={stop}"

/-- Go 1.27.0, src/internal/trace/traceviewer/http.go:259–264.
None represents an out-of-bounds index. -/
def viewUrl (view : List Nat) (ranges : List (Int × Int)) (index : Int) : Option (List Nat) :=
  if index < 0 then some (bytes "/trace?view=" ++ view)
  else ranges[index.toNat]?.map (fun (start, stop) => rangeUrl view start stop)

private def flagBit (token : List Nat) : Nat :=
  if token == bytes "stw" then 1
  else if token == bytes "background" then 2
  else if token == bytes "assist" then 4
  else if token == bytes "sweep" then 8
  else if token == bytes "perProc" then 16
  else 0

/-- Go 1.27.0, src/internal/trace/traceviewer/mmu.go:62–76.
The byte list is the value selected by http.Request.FormValue. -/
def requestUtilFlags (value : List Nat) : Nat :=
  let (flags, token) := value.foldl (fun (flags, token) byte =>
    if byte == 124 then (flags ||| flagBit token.reverse, [])
    else (flags, byte :: token)) (0, [])
  flags ||| flagBit token.reverse

theorem rangeUrl_rawView (view : List Nat) (start stop : Int) :
    rangeUrl view start stop = bytes "/trace?view=" ++ view ++ bytes s!"&start={start}&end={stop}" := rfl

theorem viewUrl_negative (view : List Nat) (ranges : List (Int × Int)) (index : Int)
    (negative : index < 0) : viewUrl view ranges index = some (bytes "/trace?view=" ++ view) := by
  simp [viewUrl, negative]

theorem requestUtilFlags_empty : requestUtilFlags [] = 0 := rfl

end GoLean.Internal.Trace.Traceviewer
