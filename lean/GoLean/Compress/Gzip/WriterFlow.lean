import GoLean.Compress.Gzip.HeaderFields
import GoLean.Hash.CRC32.Generic

namespace GoLean.Compress.Gzip

structure Flow where
  header : Bool
  closed : Bool
  error : Nat
  size : UInt32
  digest : UInt32
  buf : List Nat
  calls : List (Bool × List Nat)

structure Fields where
  level : Int
  os : Nat
  time : Nat
  extra : Option (List Nat)
  name : List Nat
  comment : List Nat

private def littleWord (word : UInt32) : List Nat :=
  (List.range 4).map fun i => (word.toNat >>> (8*i)) % 256

private def fixedHeader (fields : Fields) : List Nat :=
  let flags := (if fields.extra.isSome then 4 else 0) +
    (if fields.name.isEmpty then 0 else 8) + (if fields.comment.isEmpty then 0 else 16)
  let xfl := if fields.level == 9 then 2 else if fields.level == 1 then 4 else 0
  [31,139,8,flags] ++ littleWord (UInt32.ofNat fields.time) ++ [xfl,fields.os]

private def field (write : FieldWriter) (state : Flow)
    (operation : FieldWriter → List Nat → FieldResult) : Flow :=
  if state.error != 0 then state
  else
    let result := operation (fun i => write (i+state.calls.length)) state.buf
    {state with buf := result.buffer, error := result.error, calls := state.calls ++ result.calls}

private def prepare (fields : Fields) (write : FieldWriter) (state : Flow) : Flow :=
  if state.header || state.error != 0 then state
  else
    let header := fixedHeader fields
    let error := if write state.calls.length false header then 3 else 0
    let state : Flow := ⟨true,state.closed,error,state.size,state.digest,header,state.calls ++ [(false,header)]⟩
    let state := fields.extra.elim state (fun bytes => field write state (fun w b => writeBytes w b bytes))
    let state := if fields.name.isEmpty then state
      else field write state (fun w b => writeString w b fields.name)
    if fields.comment.isEmpty then state
    else field write state (fun w b => writeString w b fields.comment)

private def crc (initial : UInt32) (bytes : List UInt8) : UInt32 :=
  (GoLean.Hash.CRC32.simpleUpdate initial
    (some (GoLean.Hash.CRC32.simpleMakeTable 0xedb88320)) bytes).getD initial

def writerWrite (fields : Fields) (write : FieldWriter) (state : Flow) (data : List UInt8)
    (backend : List UInt8 → Nat × Nat) : Flow × Nat :=
  let state := prepare fields write state
  if state.error != 0 then (state,0)
  else
    let (n,error) := backend data
    let state : Flow := ⟨state.header,state.closed,error,state.size + UInt32.ofNat data.length,
      crc state.digest data,state.buf,state.calls⟩
    (state,n)

def writerFlush (fields : Fields) (write : FieldWriter) (state : Flow) (backend : Unit → Nat) : Flow :=
  if state.closed || state.error != 0 then state
  else
    let state := prepare fields write state
    if state.error != 0 then state else {state with error := backend ()}

def writerClose (fields : Fields) (write : FieldWriter) (state : Flow)
    (backend : Unit → Nat) (footer : List Nat → Bool) : Flow :=
  if state.closed || state.error != 0 then state
  else
    let state := prepare fields write {state with closed := true}
    if state.error != 0 then state
    else
      let failure := backend ()
      if failure != 0 then {state with error := failure}
      else
        let trailer := littleWord state.digest ++ littleWord state.size
        ⟨state.header,state.closed,if footer trailer then 3 else 0,state.size,state.digest,
          trailer ++ state.buf.drop 8,state.calls ++ [(false,trailer)]⟩

theorem writerWrite_sticky (fields : Fields) (write : FieldWriter) (state : Flow)
    (data : List UInt8) (backend : List UInt8 → Nat × Nat) (failed : state.error ≠ 0) :
    writerWrite fields write state data backend = (state,0) := by
  simp [writerWrite, prepare, failed]

theorem writerFlush_closed (fields : Fields) (write : FieldWriter) (state : Flow)
    (backend : Unit → Nat) (closed : state.closed = true) :
    writerFlush fields write state backend = state := by
  simp [writerFlush, closed]

theorem writerClose_closed (fields : Fields) (write : FieldWriter) (state : Flow)
    (backend : Unit → Nat) (footer : List Nat → Bool) (closed : state.closed = true) :
    writerClose fields write state backend footer = state := by
  simp [writerClose, closed]

end GoLean.Compress.Gzip
