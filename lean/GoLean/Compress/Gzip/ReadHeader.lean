import GoLean.Compress.Gzip.ReadString

namespace GoLean.Compress.Gzip

structure GzipHeader where
  os : Nat := 0
  time : Nat := 0
  extra : Option (List Nat) := none
  name : List Nat := []
  comment : List Nat := []

structure HeaderRead where
  header : GzipHeader := {}
  rest : List Nat
  digest : UInt32 := 0
  error : Nat := 0
  inflater : Bool

private def word (bytes : List Nat) : Nat :=
  bytes.foldr (fun byte value => byte + value*256) 0

private def update (digest : UInt32) (bytes : List Nat) : UInt32 :=
  (GoLean.Hash.CRC32.simpleUpdate digest
    (some (GoLean.Hash.CRC32.simpleMakeTable 0xedb88320)) (bytes.map UInt8.ofNat)).getD digest

private def readExtra (state : HeaderRead) : HeaderRead :=
  if state.rest.length < 2 then {state with rest := [], error := 2}
  else
    let size := state.rest.take 2
    let state := {state with rest := state.rest.drop 2, digest := update state.digest size}
    let length := word size
    if state.rest.length < length then {state with rest := [], error := 2}
    else
      let extra := state.rest.take length
      ⟨{state.header with extra := some extra}, state.rest.drop length,
        update state.digest extra, 0, state.inflater⟩

private def readText (state : HeaderRead) (comment : Bool) : HeaderRead :=
  let result := readString state.digest state.rest 1
  let header := if result.error != 0 then state.header
    else if comment then {state.header with comment := result.text}
    else {state.header with name := result.text}
  ⟨header,state.rest.drop result.consumed,result.digest,noEOF result.error,state.inflater⟩

private def checkHeaderCRC (state : HeaderRead) : HeaderRead :=
  if state.rest.length < 2 then {state with rest := [], error := 2}
  else if word (state.rest.take 2) != state.digest.toNat % 65536 then
    {state with rest := state.rest.drop 2, error := 3}
  else {state with rest := state.rest.drop 2}

/-- Go 1.27.0 compress/gzip/gunzip.go:174–243. Models finite ByteReader
input and projects inflater identity to presence. -/
def readHeader (source : List Nat) (prior : Bool) : HeaderRead :=
  if source.length < 10 then
    {rest := [], inflater := prior, error := if source.isEmpty then 1 else 2}
  else if source.take 3 != [31,139,8] then
    {rest := source.drop 10, inflater := prior, error := 3}
  else
    let flags := source[3]!
    let state : HeaderRead := ⟨{os := source[9]!,time := word ((source.drop 4).take 4)},
      source.drop 10, update 0 (source.take 10),0,prior⟩
    let state := if flags &&& 4 != 0 then readExtra state else state
    let state := if state.error == 0 && flags &&& 8 != 0 then readText state false else state
    let state := if state.error == 0 && flags &&& 16 != 0 then readText state true else state
    let state := if state.error == 0 && flags &&& 2 != 0 then checkHeaderCRC state else state
    if state.error != 0 then state else {state with digest := 0, inflater := true}

structure ReaderInit where
  parsed : HeaderRead
  multistream : Bool

def readerReset (source : List Nat) (prior : Bool) : ReaderInit :=
  ⟨readHeader source prior,true⟩

def newReader (source : List Nat) : Except Nat ReaderInit :=
  let state := readerReset source false
  if state.parsed.error == 0 then .ok state else .error state.parsed.error

def multistream (state : ReaderInit) (enabled : Bool) : ReaderInit :=
  {state with multistream := enabled}

theorem readHeader_empty (prior : Bool) :
    (readHeader [] prior).error = 1 ∧ (readHeader [] prior).inflater = prior := ⟨rfl,rfl⟩

theorem readerReset_multistream (source : List Nat) (prior : Bool) :
    (readerReset source prior).multistream = true := rfl

theorem newReader_empty : newReader [] = .error 1 := rfl

theorem multistream_fields (state : ReaderInit) (enabled : Bool) :
    (multistream state enabled).parsed = state.parsed ∧
    (multistream state enabled).multistream = enabled := ⟨rfl,rfl⟩

end GoLean.Compress.Gzip
