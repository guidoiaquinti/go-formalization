import GoLean.Compress.Gzip.ReadHeader

namespace GoLean.Compress.Gzip

structure ReaderFlow where
  digest : UInt32
  size : UInt32
  error : Nat
  multi : Bool

private def word (bytes : List Nat) : Nat :=
  bytes.foldr (fun byte value => byte + value*256) 0

private def digestBytes (crc : UInt32) (bytes : List Nat) : UInt32 :=
  (GoLean.Hash.CRC32.simpleUpdate crc
    (some (GoLean.Hash.CRC32.simpleMakeTable 0xedb88320)) (bytes.map UInt8.ofNat)).getD crc

structure Reply where
  data : List Nat
  error : Nat

structure ReadResult where
  state : ReaderFlow
  output : List Nat
  error : Nat
  rest : List Nat
  reads : Nat
  resets : Nat

private def finishMember (state : ReaderFlow) (source : List Nat) (output : List Nat) :
    ReadResult :=
  if source.length < 8 then
    ⟨{state with error := 2},output,2,[],1,0⟩
  else
    let digest := word (source.take 4)
    let size := word ((source.drop 4).take 4)
    let rest := source.drop 8
    if digest != state.digest.toNat || size != state.size.toNat then
      ⟨{state with error := 5},output,5,rest,1,0⟩
    else
      let state := {state with digest := 0, size := 0}
      if !state.multi then ⟨state,output,1,rest,1,0⟩
      else
        let header := readHeader rest true
        let state := {state with digest := header.digest, error := header.error}
        ⟨state,output,header.error,header.rest,1,if header.error == 0 then 1 else 0⟩

private def loop (state : ReaderFlow) (source : List Nat) : List Reply → ReadResult
  | [] => ⟨state,[],state.error,source,0,0⟩
  | reply :: rest =>
    let state : ReaderFlow := ⟨digestBytes state.digest reply.data, state.size + UInt32.ofNat reply.data.length,
      reply.error, state.multi⟩
    if reply.error != 1 then ⟨state,reply.data,reply.error,source,1,0⟩
    else
      let member := finishMember state source reply.data
      if member.error != 0 || !reply.data.isEmpty then member
      else
        let next := loop member.state member.rest rest
        {next with reads := next.reads+1, resets := next.resets+member.resets}

/-- Go 1.27.0 compress/gzip/gunzip.go:246–286. The finite inflater
script supplies decoded bytes and normalized error identities. -/
def readerRead (state : ReaderFlow) (source : List Nat) (replies : List Reply) : ReadResult :=
  if state.error != 0 then ⟨state,[],state.error,source,0,0⟩
  else loop state source replies

/-- Go 1.27.0 compress/gzip/gunzip.go:290. -/
def readerClose (_state : ReaderFlow) (closeInflater : Unit → Nat) : Nat :=
  closeInflater ()

theorem readerRead_sticky (state : ReaderFlow) (source : List Nat) (replies : List Reply)
    (failed : state.error ≠ 0) :
    readerRead state source replies = ⟨state,[],state.error,source,0,0⟩ := by
  simp [readerRead, failed]

theorem readerClose_delegates (state : ReaderFlow) (closeInflater : Unit → Nat) :
    readerClose state closeInflater = closeInflater () := rfl

end GoLean.Compress.Gzip
