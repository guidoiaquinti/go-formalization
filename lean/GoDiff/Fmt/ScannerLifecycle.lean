import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScannerLifecycle

open GoLean.Fmt

private def fields (state : ScanLifecycle) : String :=
  let saved := state.save
  String.intercalate "," [toString saved.valid, toString saved.newlineSpace,
    toString saved.newlineEnd, toString saved.argumentLimit, toString saved.limit,
    toString saved.width, toString state.count, toString state.eof, toString state.reader,
    toString state.length, toString state.capacity]

def main : IO Unit := runTuple fun row => do
  let [flags, count, limit, width, length, capacity] := row
    | throw (IO.userError "expected fmt scanner lifecycle input")
  let bit := flags.toNat.testBit
  let old : ScanSave := ⟨bit 3, bit 4, bit 5, limit-1, limit, width⟩
  let cached : ScanLifecycle := ⟨old, count, bit 6, 1, length.toNat, capacity.toNat⟩
  let initialized := newScanState cached (bit 0) (bit 1) (bit 2)
  return fields initialized ++ "|" ++ fields (freeScanState initialized old)
