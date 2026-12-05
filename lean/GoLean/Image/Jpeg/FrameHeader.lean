import GoLean.Image.Jpeg.RawTransfer

namespace GoLean.Image.Jpeg

structure FrameComponent where
  id : Nat := 0
  quant : Nat := 0
  h : Nat := 0
  v : Nat := 0
  expandH : Nat := 0
  expandV : Nat := 0
  deriving Inhabited

structure FrameHeader where
  bits : HuffmanBits
  scratch : Array Nat
  count : Nat
  width : Nat
  height : Nat
  maxH : Nat
  maxV : Nat
  components : Array FrameComponent

private def readComponent (s : FrameHeader) (i : Nat) : Nat × FrameHeader :=
  let id := s.scratch[6+3*i]!
  let c := { s.components[i]! with id }
  let s := { s with components := s.components.set! i c }
  if (List.range i).any (fun j => s.components[j]!.id == id) then (6,s)
  else
    let quant := s.scratch[8+3*i]!
    let c := { c with quant }
    let s := { s with components := s.components.set! i c }
    if quant > 3 then (7,s)
    else
      let hv := s.scratch[7+3*i]!
      let h := hv/16
      let v := hv%16
      if h < 1 || h > 4 || v < 1 || v > 4 then (8,s)
      else
        let first := s.components[0]!
        let unsupportedFour := s.count == 4 &&
          (if i == 0 then hv != 17 && hv != 34
           else if i < 3 then hv != 17
           else first.h != h || first.v != v)
        if h == 3 || v == 3 || unsupportedFour then (9,s)
        else
          let h := if s.count == 1 then 1 else h
          let v := if s.count == 1 then 1 else v
          (0,{ s with maxH := max s.maxH h, maxV := max s.maxV v,
                      components := s.components.set! i { c with h, v } })

private def finishFrame (s : FrameHeader) : Nat × FrameHeader :=
  let indices := List.range s.count
  let (err,next) := indices.foldl (fun (err,next) i =>
    if err == 0 then readComponent next i else (err,next)) (0,s)
  if err != 0 then (err,next)
  else if next.count == 3 && indices.any (fun i =>
    let c := next.components[i]!
    next.maxH % c.h != 0 || next.maxV % c.v != 0) then (9,next)
  else
    let comps := indices.foldl (fun comps i =>
      let c := comps[i]!
      comps.set! i { c with expandH := next.maxH/c.h, expandV := next.maxV/c.v }) next.components
    (0,{ next with components := comps })

/-- Go 1.27.0 image/jpeg/reader.go:307–427, for a finite input stream.
The result keeps state changes preceding validation or reader errors. -/
def processSOF (s : FrameHeader) (length : Nat) : Nat × FrameHeader :=
  if s.count != 0 then (1,s)
  else
    let n := if length == 9 then 1 else if length == 15 then 3 else if length == 18 then 4 else 0
    if n == 0 then (2,s)
    else
      let (err,header,bits) := readFull s.bits (s.scratch.extract 0 length)
      let s := { s with bits, count := n, scratch := header ++ s.scratch.extract length s.scratch.size }
      if err.isSome then (3,s)
      else if header[0]! != 8 then (4,s)
      else
        let s := { s with height := 256*header[1]!+header[2]!, width := 256*header[3]!+header[4]! }
        if header[5]! != n then (5,s) else finishFrame s

theorem processSOF_duplicate (s : FrameHeader) (n : Nat) (h : s.count ≠ 0) :
    processSOF s n = (1,s) := by simp [processSOF,h]

end GoLean.Image.Jpeg
