import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.CMACMAC

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack (n : Int) : CMACBytes :=
  (List.range 16).map (fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (15 - i))))

private def transcript : List Int → List (CMACBytes × CMACBytes)
  | input :: output :: tail => (unpack input, unpack output) :: transcript tail
  | _ => []

def main : IO Unit := runTuple fun row => do
  match row with
  | length :: k1 :: k2 :: rest =>
    let blocks := (length.toNat + 15) / 16
    let message := (((rest.take blocks).flatMap unpack).take length.toNat)
    let table := transcript (rest.drop blocks)
    let encrypt := fun input => (table.find? (fun pair => pair.1 == input)).map Prod.snd
    return match cmacMAC encrypt (unpack k1) (unpack k2) message with
    | none => "unexpected encryption input"
    | some tag => toString (tag.foldl (fun value byte => 256 * value + byte.toNat) 0)
  | _ => throw (IO.userError "expected message length, subkeys, blocks, and encryption transcript")
