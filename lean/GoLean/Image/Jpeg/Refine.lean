import GoLean.Image.Jpeg.DecodeHuffman
import GoLean.Image.Jpeg.WriteBlock

namespace GoLean.Image.Jpeg

structure Refinement where
  bits : HuffmanBits
  block : Array (BitVec 32)
  eob : Nat

private def refineLoop (s : Refinement) (zig stop : Nat) (nz : Int) (delta : BitVec 32) :
    Nat → Except ByteError Nat × Refinement
  | 0 => (.ok zig,s)
  | fuel + 1 =>
    if zig > stop then (.ok zig,s)
    else
      let i := unzig[zig]!
      let value := s.block[i]!
      if value == 0 then
        if nz == 0 then (.ok zig,s) else refineLoop s (zig+1) stop (nz-1) delta fuel
      else
        let (bit,bits) := decodeBit s.bits
        let next := { s with bits }
        match bit with
        | .error e => (.error e,next)
        | .ok bit =>
          let value := if !bit then value else if value.toInt ≥ 0 then value+delta else value-delta
          refineLoop { next with block := s.block.set! i value } (zig+1) stop nz delta fuel

/-- Go 1.27.0 image/jpeg/scan.go:426–450. Zigzag positions are in bounds. -/
def refineNonZeroes (s : Refinement) (zig stop : Nat) (nz : Int) (delta : BitVec 32) :=
  refineLoop s zig stop nz delta (stop+1)

inductive RefineError where
  | input (cause : ByteError)
  | huffman (cause : HuffmanError)
  | unexpectedCode | excessCoefficients | invalidDC

private def refineAC (h : DecoderHuffman) (s : Refinement) (zig stop : Nat) (delta : BitVec 32) :
    Nat → Option RefineError × Refinement
  | 0 => (none,s)
  | fuel + 1 =>
    if s.eob > 0 then
      let (r,next) := refineNonZeroes { s with eob := s.eob-1 } zig stop (-1) delta
      match r with
      | .error e => (some (.input e),next)
      | .ok _ => (none,next)
    else if zig > stop then (none,s)
    else
      let (result,bits) := decodeHuffman h s.bits
      let s := { s with bits }
      match result with
      | .error e => (some (.huffman e),s)
      | .ok value =>
        let run := value / 16
        let low := value % 16
        if low == 0 && run != 15 then
          let s := { s with eob := 2^run }
          let (extra,bits) := if run == 0 then (.ok 0,s.bits) else decodeBits s.bits run
          let s := { s with bits }
          match extra with
          | .error e => (some (.input e),s)
          | .ok extra => refineAC h { s with eob := s.eob ||| extra.toNat } zig stop delta fuel
        else if low > 1 then (some .unexpectedCode,s)
        else
          let (sign,bits) := if low == 1 then decodeBit s.bits else (.ok true,s.bits)
          let s := { s with bits }
          match sign with
          | .error e => (some (.input e),s)
          | .ok sign =>
            let (r,next) := refineNonZeroes s zig stop run delta
            match r with
            | .error e => (some (.input e),next)
            | .ok pos =>
              if pos > stop then (some .excessCoefficients,next)
              else
                let block := if low == 1 then next.block.set! unzig[pos]! (if sign then delta else -delta)
                             else next.block
                refineAC h { next with block } (pos+1) stop delta fuel

/-- Go 1.27.0 image/jpeg/scan.go:348–423. The invalidDC tag represents
the unreachable panic when the DC scan has a nonzero ending index. -/
def refine (h : DecoderHuffman) (s : Refinement) (zig stop : Nat) (delta : BitVec 32) :
    Option RefineError × Refinement :=
  if zig == 0 then
    if stop != 0 then (some .invalidDC,s)
    else
      let (bit,bits) := decodeBit s.bits
      let next := { s with bits }
      match bit with
      | .error e => (some (.input e),next)
      | .ok false => (none,next)
      | .ok true => (none,{ next with block := s.block.set! 0 (s.block[0]! ||| delta) })
  else refineAC h s zig stop delta (stop+3)

theorem refineNonZeroes_empty (s : Refinement) (delta : BitVec 32) :
    refineNonZeroes s 1 0 0 delta = (.ok 1,s) := rfl

theorem refine_invalidDC (h : DecoderHuffman) (s : Refinement) (delta : BitVec 32) :
    (refine h s 0 1 delta).1 = some .invalidDC := rfl

end GoLean.Image.Jpeg
