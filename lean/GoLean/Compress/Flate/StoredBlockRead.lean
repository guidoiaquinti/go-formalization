import GoLean.Compress.Flate.DictionaryState

namespace GoLean.Compress.Flate.StoredBlockRead

abbrev Bytes := List (BitVec 8)

structure Source where
  pending : Bytes
  chunk : Nat
  terminal : Nat
  withLast : Bool
  calls : Nat := 0

structure Reader where
  source : Source
  window : DictionaryState
  offset : Nat
  word : Nat
  width : Nat
  header : Bytes
  final : Bool
  error : Nat
  output : Bytes
  step : Nat
  copyLen : Nat
  callbacks : Nat := 0

private def readFull (reader : Source) (count : Nat) : Bytes × Source × Nat :=
  let used := min count reader.pending.length
  let blocks := (used+reader.chunk-1)/reader.chunk
  let exhausted := used < count
  let terminalCall := exhausted && (!reader.withLast || used == 0)
  let updated :=
    { reader with pending := reader.pending.drop used,
                  calls := reader.calls + blocks + if terminalCall then 1 else 0 }
  (reader.pending.take used, updated,
    if !exhausted then 0 else if reader.terminal == 1 then 2 else reader.terminal)

private def flush (s : Reader) : Reader :=
  let (view,window) := readFlush s.window
  { s with window, output := view.bytes }

/-- Go 1.27.0 compress/flate/inflate.go:678. -/
def finishBlock (s : Reader) : Reader :=
  let s := if !s.final then s
    else { (if availRead s.window == 0 then s else flush s) with error := 1 }
  { s with step := 1 }

private def fill (window : DictionaryState) (data : Bytes) : DictionaryState :=
  let low := window.written
  let bytes := window.backing.take low ++ data ++ window.backing.drop (low+data.length)
  writeMark { window with backing := bytes } data.length

/-- Go 1.27.0 compress/flate/inflate.go:655. -/
def copyData (s : Reader) : Reader :=
  let count := min (availWrite s.window) s.copyLen
  let (data,source,issue) := readFull s.source count
  let next := { s with source, offset := s.offset+data.length, copyLen := s.copyLen-data.length,
                       window := fill s.window data }
  if issue != 0 then { next with error := issue }
  else if availWrite next.window == 0 || next.copyLen > 0 then { flush next with step := 2 }
  else finishBlock next

private def little16 (bytes : Bytes) : Nat := bytes[0]!.toNat+256*bytes[1]!.toNat

/-- Go 1.27.0 compress/flate/inflate.go:623. -/
def dataBlock (s : Reader) : Reader :=
  let (data,source,issue) := readFull s.source 4
  let header := data ++ s.header.drop data.length
  let next := { s with source, offset := s.offset+data.length, word := 0, width := 0, header }
  if issue != 0 then { next with error := issue }
  else
    let count := little16 header
    let complement := little16 (header.drop 2)
    if complement != 65535-count then { next with error := 4 }
    else if count == 0 then finishBlock (flush next)
    else copyData { next with copyLen := count }

structure Callback where
  code : Nat
  value : Nat

structure ReadResult where
  state : Reader
  bytes : Bytes
  result : Nat

private def outputFor (value : Nat) : Bytes :=
  (List.range (value % 5)).map (fun i => BitVec.ofNat 8 (value+i))

private def act (s : Reader) (callback : Callback) : Reader × Bool :=
  let s := { s with callbacks := s.callbacks+1 }
  match callback.code with
  | 0 =>
    let window := (writeByte s.window (BitVec.ofNat 8 callback.value)).getD s.window
    ({ s with window, offset := s.offset+1 },false)
  | 1 => ({ s with output := outputFor callback.value },false)
  | 2 => ({ s with error := 1+callback.value%3,
                    output := if callback.value % 2 == 1 then outputFor callback.value else [] },false)
  | _ => (s,true)

/-- Go 1.27.0 compress/flate/inflate.go:335, with a finite callback schedule. -/
def read (s : Reader) (capacity : Nat) (callbacks : List Callback) : ReadResult :=

    if !s.output.isEmpty then
      let n := min capacity s.output.length
      let rest := s.output.drop n
      ⟨{ s with output := rest },s.output.take n,if rest.isEmpty then s.error else 0⟩
    else if s.error != 0 then ⟨s,[],s.error⟩
    else
      match callbacks with
      | [] => ⟨s,[],5⟩
      | action :: todo =>
        let (next,panic) := act s action
        if panic then ⟨next,[],5⟩
        else
          let next := if next.error != 0 && next.output.isEmpty then flush next else next
          read next capacity todo
termination_by callbacks.length

theorem finishBlock_nonfinal (s : Reader) (nonfinal : s.final = false) :
    finishBlock s = { s with step := 1 } := by
  simp [finishBlock,nonfinal]

theorem copyData_short (s : Reader)
    (short : s.source.pending.length < min (availWrite s.window) s.copyLen)
    (eof : s.source.terminal = 1) :
    (copyData s).error = 2 := by
  simp [copyData,readFull,Nat.min_eq_right (Nat.le_of_lt short),short,eof]

theorem dataBlock_emptyEOF (s : Reader) (empty : s.source.pending = []) (eof : s.source.terminal = 1) :
    (dataBlock s).error = 2 ∧ (dataBlock s).width = 0 := by
  simp [dataBlock,readFull,empty,eof]

theorem read_sticky (s : Reader) (capacity : Nat) (callbacks : List Callback)
    (empty : s.output = []) (failed : s.error ≠ 0) :
    (read s capacity callbacks).result = s.error := by
  rw [read.eq_def]
  simp [empty,failed]

end GoLean.Compress.Flate.StoredBlockRead
