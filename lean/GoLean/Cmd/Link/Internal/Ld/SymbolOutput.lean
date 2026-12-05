import GoLean.Cmd.Link.Internal.Ld.OutBufWords

namespace GoLean.Cmd.Link.Internal.Ld.SymbolOutput

open OutBufWords (Buffer)

structure Symbol where
  address : Nat
  size : Nat
  bytes : List Nat

structure Written where
  out : Buffer
  window : List Nat
  retainsData : Bool

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:307–323. An ordinary
external symbol copies its bytes and releases data. A generated symbol
instead reserves its size and points at the output window. -/
def writeSym (out : Buffer) (symbol : Symbol) (generated : Bool) : Written :=
  let pos := out.offset.toNat
  let bytes := if generated then
    ((out.bytes.drop pos).take symbol.size) ++
      List.replicate (symbol.size - (out.bytes.length-pos)) 0
    else symbol.bytes
  ⟨OutBufWords.write out bytes, bytes, generated && symbol.size > 0⟩

private def padBytes (pad : List Nat) (size : Nat) : List Nat :=
  (List.range size).map (fun i => pad[i % pad.length]!)

private def emit (pad : List Nat) (finish : Nat) :
    Nat → List Symbol → List Nat
  | pos, [] => padBytes pad (finish-pos)
  | pos, s :: rest =>
    padBytes pad (s.address-pos) ++ s.bytes ++
      padBytes pad (s.size-s.bytes.length) ++ emit pad finish (s.address+s.size) rest

private def block (symbols : List Symbol) (start size : Nat) (pad : List Nat) : List Nat :=
  let finish := start+size
  let chosen := (symbols.dropWhile (·.address < start)).takeWhile (fun s => s.address+s.size ≤ finish)
  if size = 0 || chosen.isEmpty then [] else emit pad finish start chosen

/-- Go 1.27.0 src/cmd/link/internal/ld/data.go:1020–1022, 1031–1156.
Produce one bounded block of ordered top-level, non-relocated text symbols. -/
def codeblkPad (symbols : List Symbol) (start size : Nat) (pad : List Nat) : List Nat :=
  block symbols start size pad

/-- Go 1.27.0 src/cmd/link/internal/ld/data.go:1190–1199. Use an initial
zero-filled result and bounded, non-relocated data symbols. -/
def datblkBytes (symbols : List Symbol) (start size : Nat) : List Nat :=
  let bytes := block symbols start size [0]
  bytes ++ List.replicate (size-bytes.length) 0

theorem writeSym_ordinary (out : Buffer) (symbol : Symbol) :
    (writeSym out symbol false).retainsData = false := rfl
theorem codeblkPad_empty (start size : Nat) (pad : List Nat) :
    codeblkPad [] start size pad = [] := by simp [codeblkPad, block]
theorem datblkBytes_empty (start size : Nat) :
    datblkBytes [] start size = List.replicate size 0 := by simp [datblkBytes, block]

end GoLean.Cmd.Link.Internal.Ld.SymbolOutput
