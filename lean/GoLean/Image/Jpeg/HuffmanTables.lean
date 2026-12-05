import GoLean.Image.Jpeg.RawTransfer

namespace GoLean.Image.Jpeg

structure DecoderHuffman where
  size : Int := -1
  lookup : Array Nat := Array.replicate 256 0
  values : Array Nat := Array.replicate 256 0
  ranges : List (Int × Int × Int) := List.replicate 16 (0,0,0)
  deriving Inhabited

structure HuffmanTables where
  bits : HuffmanBits
  scratch : Array Nat
  tables : Array DecoderHuffman
  baseline : Bool

private def derive (h : DecoderHuffman) (counts : List Nat) : DecoderHuffman :=
  let (lut,_,_) := (counts.take 8).zipIdx.foldl (fun (lut, code, index) (count, i) =>
    let baseCode := code * 2
    let table := (List.range count).foldl (fun table j =>
      let base := ((baseCode+j) <<< (7-i)) % 256
      let entry := 256 * h.values[index+j]! + (2+i)
      (List.range (2^(7-i))).foldl (fun table k => table.set! (base ||| k) entry) table) lut
    (table,baseCode+count,index+count)) (Array.replicate 256 0,0,0)
  let (ranges,_,_) := counts.foldl (fun (ranges,code,index) (count : Nat) =>
    if count == 0 then ((-1,-1,-1)::ranges, code*2,index)
    else ((code,code + Int.ofNat count - 1,index)::ranges, (code+count)*2,index+count))
    ([],0,0)
  { h with lookup := lut, ranges := ranges.reverse }

private def tableLoop (s : HuffmanTables) (length : Nat) :
    Nat → Nat × HuffmanTables
  | 0 => (if length == 0 then 0 else 2, s)
  | fuel + 1 =>
    if length == 0 then (0,s)
    else if length < 17 then (2,s)
    else
      let (err, header, bits) := readFull s.bits (s.scratch.extract 0 17)
      let s := { s with bits, scratch := header ++ s.scratch.extract 17 s.scratch.size }
      if err.isSome then (1,s)
      else
        let tc := header[0]! / 16
        let th := header[0]! % 16
        if tc > 1 then (3,s)
        else if th > 3 || (s.baseline && th > 1) then (4,s)
        else
          let index := tc * 4 + th
          let counts := (header.extract 1 17).toList
          let n := counts.sum
          let table := { s.tables[index]! with size := Int.ofNat n }
          let s := { s with tables := s.tables.set! index table }
          if n == 0 then (5,s)
          else if n > 256 then (6,s)
          else if length < n+17 then (2,s)
          else
            let (err, copied, bits) := readFull s.bits (table.values.extract 0 n)
            let table := { table with values := copied ++ table.values.extract n 256 }
            let table := if err.isSome then table else derive table counts
            let next := { s with bits, tables := s.tables.set! index table }
            if err.isSome then (1,next) else tableLoop next (length-n-17) fuel

/-- Go 1.27.0 image/jpeg/huffman.go:110–192, for finite byte input and
initialized decoder tables. Result codes distinguish validation failures. -/
def processDHT (s : HuffmanTables) (length : Nat) : Nat × HuffmanTables :=
  tableLoop s length (length / 17 + 1)

theorem processDHT_shortHeader (s : HuffmanTables) :
    processDHT s 16 = (2,s) := rfl

end GoLean.Image.Jpeg
