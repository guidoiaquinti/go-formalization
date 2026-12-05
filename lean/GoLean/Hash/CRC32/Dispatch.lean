import GoLean.Hash.CRC32.Generic

namespace GoLean.Hash.CRC32.Dispatch

inductive TableRef where
  | missing
  | ieee
  | castagnoli
  | other (contents : Table)

private def ieeeTable : Table := simpleMakeTable 0xedb88320
private def castagnoliTable : Table := simpleMakeTable 0x82f63b78

def TableRef.contents : TableRef → Option Table
  | .missing => none
  | .ieee => some ieeeTable
  | .castagnoli => some castagnoliTable
  | .other table => some table

structure InitState where
  ieee : Bool
  castagnoli : Bool

inductive Route where
  | generic
  | ieee
  | castagnoli
  deriving DecidableEq

structure UpdateResult where
  route : Route
  initialized : InitState
  word : Option UInt32

/-- Go 1.27.0, src/hash/crc32/crc32.go:202–213. Shared IEEE and
Castagnoli routes project the delegated CRC operation to the generated table.
The optional word represents a panic before a result. -/
def update (state : InitState) (crc : UInt32) (table : TableRef)
    (bytes : List UInt8) (checkInitIEEE : Bool) : UpdateResult :=
  match table with
  | .castagnoli =>
    ⟨if state.castagnoli then .castagnoli else .generic,
      state, simpleUpdate crc (some castagnoliTable) bytes⟩
  | .ieee =>
    let initialized := if checkInitIEEE then { state with ieee := true } else state
    ⟨.ieee, initialized,
      if initialized.ieee then simpleUpdate crc (some ieeeTable) bytes else none⟩
  | other => ⟨.generic, state, simpleUpdate crc other.contents bytes⟩

def publicUpdate (state : InitState) (crc : UInt32) (table : TableRef)
    (bytes : List UInt8) : UpdateResult :=
  update state crc table bytes true

def checksum (state : InitState) (table : TableRef) (bytes : List UInt8) : UpdateResult :=
  publicUpdate state 0 table bytes

/-- Go 1.27.0, src/hash/crc32/crc32.go:243–246. This entry initializes
IEEE directly and calls its selected backend without testing a table pointer. -/
def checksumIEEE (state : InitState) (bytes : List UInt8) : UpdateResult :=
  ⟨.ieee, { state with ieee := true }, simpleUpdate 0 (some ieeeTable) bytes⟩

structure DigestState where
  word : UInt32
  table : TableRef

/-- Go 1.27.0, src/hash/crc32/crc32.go:223–228. A successful result
contains the byte count; failure retains the old receiver before assignment. -/
def write (state : InitState) (digest : Option DigestState) (bytes : List UInt8) :
    Option DigestState × Option Nat :=
  match digest with
  | none => (none, none)
  | some original =>
    match (update state original.word original.table bytes false).word with
    | none => (some original, none)
    | some word => (some { original with word := word }, some bytes.length)

theorem update_spec (state : InitState) (crc : UInt32) (table : TableRef)
    (bytes : List UInt8) (checkInitIEEE : Bool) :
    update state crc table bytes checkInitIEEE =
      let isIEEE := match table with | .ieee => true | _ => false
      let isCastagnoli := match table with | .castagnoli => state.castagnoli | _ => false
      let ready := state.ieee || (isIEEE && checkInitIEEE)
      ⟨if isCastagnoli then .castagnoli else if isIEEE then .ieee else .generic,
        ⟨ready, state.castagnoli⟩,
        if isIEEE && !ready then none else simpleUpdate crc table.contents bytes⟩ := by
  cases state with
  | mk ieee castagnoli =>
    cases table <;> cases ieee <;> cases castagnoli <;> cases checkInitIEEE <;> rfl

theorem publicUpdate_spec (state : InitState) (crc : UInt32) (table : TableRef)
    (bytes : List UInt8) :
    publicUpdate state crc table bytes =
      ⟨(update state crc table bytes true).route,
        (update state crc table bytes true).initialized,
        simpleUpdate crc table.contents bytes⟩ := by
  cases table <;> rfl

theorem checksum_spec (state : InitState) (table : TableRef) (bytes : List UInt8) :
    checksum state table bytes =
      ⟨(update state 0 table bytes true).route,
        (update state 0 table bytes true).initialized,
        simpleUpdate 0 table.contents bytes⟩ :=
  publicUpdate_spec state 0 table bytes

theorem checksumIEEE_spec (state : InitState) (bytes : List UInt8) :
    checksumIEEE state bytes = checksum state .ieee bytes := rfl

theorem write_spec (state : InitState) (digest : DigestState) (bytes : List UInt8) :
    write state (some digest) bytes =
      let result := (update state digest.word digest.table bytes false).word
      (some ⟨result.getD digest.word, digest.table⟩, result.map (fun _ => bytes.length)) := by
  cases digest with
  | mk word table =>
    cases result : (update state word table bytes false).word <;> simp [write, result]

theorem write_nil (state : InitState) (bytes : List UInt8) :
    write state none bytes = (none, none) := rfl

end GoLean.Hash.CRC32.Dispatch
