import GoLean.Compress.Flate.ReverseBits
import GoLean.Compress.Flate.NoEOF

namespace GoLean.Compress.Flate.HuffmanDecoding

structure Decoder where
  minimum : Nat := 0
  chunks : Array Nat := Array.replicate 512 0
  links : Array (Array Nat) := #[]
  linkMask : Nat := 0

private def minMax (lengths : List Nat) : Nat × Nat :=
  let active := lengths.filter (· != 0)
  (active.min?.getD 0, active.max?.getD 0)

private def canonical (lengths : List Nat) : Nat × Array Nat :=
  let counts := lengths.foldl (fun table n =>
    if n == 0 then table else table.modify n (·+1)) (Array.replicate 16 0)
  let maximum := lengths.max?.getD 0
  (List.range maximum).foldl (fun (next,table) i =>
    let code := 2*next
    (code+counts[i+1]!,table.set! (i+1) code)) (0,Array.replicate 16 0)

private def reverseWord (code width : Nat) : Nat :=
  (reverseBits (BitVec.ofNat 16 code) (BitVec.ofNat 8 width)).toNat

private def repeatAt (values : Array Nat) (start width value : Nat) : Array Nat :=
  let stride := 2^width
  let count := (values.size+stride-1-start)/stride
  (List.range count).foldl (fun table index => table.set! (start+index*stride) value) values

private def initializeLinks (d : Decoder) (maximum : Nat) (starts : Array Nat) : Decoder :=
  if maximum ≤ 9 then d
  else
    let size := 2^(maximum-9)
    let first := starts[10]!/2
    let links := Array.replicate (512-first) (Array.replicate size 0)
    let chunks := (List.range (512-first)).foldl (fun chunks i =>
      chunks.set! (reverseWord (first+i) 9) (16*i+10)) d.chunks
    { d with links, chunks, linkMask := size-1 }

private def assign (d : Decoder) (starts : Array Nat) (lengths : List Nat) : Decoder :=
  (lengths.zipIdx.foldl (fun ((d : Decoder),codes) (width,idx) =>
    if width == 0 then (d,codes)
    else
      let code := codes[width]!
      let reverse := reverseWord code width
      let cell := 16*idx+width
      let updated :=
        if width ≤ 9 then { d with chunks := repeatAt d.chunks reverse width cell }
        else
          let group := d.chunks[reverse % 512]! / 16
          { d with links := d.links.modify group (fun link => repeatAt link (reverse/512) (width-9) cell) }
      (updated,codes.set! width (code+1))) (d,starts)).1

/-- Go 1.27.0 compress/flate/inflate.go:116. The supplied lengths are
within the native 0–15 interval. An absent tree and a one-symbol tree
are accepted. All other accepted tables must fill the coding space. -/
def init (existing : Decoder) (lengths : List Nat) : Bool × Decoder :=
  let d : Decoder := if existing.minimum == 0 then existing else {}
  let (minimum,maximum) := minMax lengths
  if maximum == 0 then (true,d)
  else
    let (code,starts) := canonical lengths
    if code != 2^maximum && !(code == 1 && maximum == 1) then (false,d)
    else (true,assign (initializeLinks { d with minimum } maximum starts) starts lengths)

def fixedLengths : List Nat :=
  List.replicate 144 8 ++ List.replicate 112 9 ++ List.replicate 24 7 ++ List.replicate 8 8

def fixedHuffmanDecoderInit (ready : Bool) (d : Decoder) : Bool × Decoder :=
  if ready then (true,d) else (true,(init d fixedLengths).2)

structure Buffer where
  bits : BitVec 32
  width : Nat
  offset : Nat
  pending : List Nat
  failure : ReadError
  stored : Nat := 0
  attempts : Nat := 0

structure Read where
  state : Buffer
  result : Nat
  symbol : Nat := 0

private def readByte (b : Buffer) (shift : Nat) : Read :=
  match b.pending with
  | [] =>
    let error := match noEOF b.failure with | .unexpectedEOF => 1 | _ => 2
    ⟨{ b with attempts := b.attempts+1 },error,0⟩
  | byte :: rest =>
    ⟨{ b with bits := b.bits ||| (BitVec.ofNat 32 byte <<< shift),
               width := b.width+8, offset := b.offset+1, pending := rest, attempts := b.attempts+1 },0,0⟩

/-- Go 1.27.0 compress/flate/inflate.go:696. -/
def moreBits (b : Buffer) : Read := readByte b b.width

private def cell (d : Decoder) (bits : Nat) : Nat :=
  let atRoot := d.chunks[bits % 512]!
  if atRoot % 16 ≤ 9 then atRoot
  else d.links[atRoot/16]![bits/512 &&& d.linkMask]!

private def decode (d : Decoder) : Nat → Buffer → Nat → Read
  | 0, b, _ => ⟨b,3,0⟩
  | fuel+1, b, need =>
    if b.width < need then
      let next := readByte b (b.width % 32)
      if next.result != 0 then next else decode d fuel next.state need
    else
      let code := cell d b.bits.toNat
      let width := code % 16
      if width == 0 then ⟨{ b with stored := 3 },3,0⟩
      else if width ≤ b.width then
        ⟨{ b with bits := b.bits >>> width, width := b.width-width },0,code/16⟩
      else decode d fuel b width

def huffSym (d : Decoder) (b : Buffer) : Read := decode d (b.pending.length+16) b d.minimum

theorem init_empty (d : Decoder) :
    (init d []).1 = true := by simp [init,minMax]

theorem fixedHuffmanDecoderInit_cached (d : Decoder) :
    fixedHuffmanDecoderInit true d = (true,d) := rfl

theorem moreBits_eof (word : BitVec 32) (width offset stored attempts : Nat) :
    (moreBits ⟨word,width,offset,[],.eof,stored,attempts⟩).result = 1 := rfl

theorem huffSym_empty (b : Buffer) : (huffSym {} b).result = 3 := by
  have bound : b.bits.toNat % 512 < 512 := Nat.mod_lt _ (by decide)
  have noCode : cell {} b.bits.toNat = 0 := by
    simp [cell, getElem!_pos, bound]
  unfold huffSym
  rw [show b.pending.length + 16 = (b.pending.length + 15) + 1 by rfl, decode]
  simp [noCode]

end GoLean.Compress.Flate.HuffmanDecoding
