import GoLean.Runtime.PageSearch

namespace GoLean.Runtime.PageCache

structure Cache where
  base : UInt64
  free : UInt64
  scavenged : UInt64

def empty (c : Cache) : Bool := c.free == 0

private def popCount (word : UInt64) : UInt64 :=
  (List.range 64).foldl (fun n i => n + ((word >>> i.toUInt64) &&& 1)) 0

private def take (c : Cache) (i : Nat) (pages : UInt64) : Cache × UInt64 × UInt64 :=
  let widthMask := if pages >= 64 then 0xffffffffffffffff else ((1 : UInt64) <<< pages) - 1
  let mask := widthMask <<< i.toUInt64
  let n := popCount (c.scavenged &&& mask)
  ({ c with free := c.free &&& ~~~mask, scavenged := c.scavenged &&& ~~~mask },
    c.base + i.toUInt64 * 8192, n * 8192)

def allocN (c : Cache) (pages : UInt64) : Cache × UInt64 × UInt64 :=
  let i := GoLean.Runtime.PageSearch.findBitRange64 c.free pages.toNat
  if i >= 64 then (c, 0, 0) else take c i pages

def alloc (c : Cache) (pages : UInt64) : Cache × UInt64 × UInt64 :=
  if empty c then (c, 0, 0)
  else if pages == 1 then
    let i := ((List.range 64).find? (fun bit => (c.free >>> bit.toUInt64) &&& 1 != 0)).getD 0
    take c i 1
  else allocN c pages

theorem empty_free_zero (addr scav : UInt64) : empty ⟨addr, 0, scav⟩ = true := rfl
theorem alloc_empty (addr scav pages : UInt64) :
    alloc ⟨addr, 0, scav⟩ pages = (⟨addr, 0, scav⟩, 0, 0) := rfl
set_option maxRecDepth 4096 in

theorem allocN_contiguous :
    allocN ⟨1, 6, 7⟩ 2 = (⟨1, 0, 1⟩, 8193, 16384) := rfl

end GoLean.Runtime.PageCache
