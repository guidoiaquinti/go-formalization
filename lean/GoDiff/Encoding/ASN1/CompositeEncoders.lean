import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.CompositeEncoders

open GoLean.Encoding.ASN1

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

private def chunks : List Nat → Nat → IO (List (List Nat))
  | [], _ => pure []
  | count :: tail, fuel+1 =>
    return (tail.take count) :: (← chunks (tail.drop count) fuel)
  | _, _ => throw (IO.userError "incomplete TLV fixture")

private def trace (events : List Nat) : String :=
  String.intercalate "," (events.map toString)

private def describe (length : Nat × List Nat) (result : List Nat × List Nat) : String :=
  s!"{length.1}:{trace length.2}:{hex result.1}:{trace result.2}"

def main : IO Unit := runTuple fun row => do
  let op :: extra :: args := row.map Int.toNat | throw (IO.userError "expected operation")
  if op = 1 then
    let size := oidEncoderLen args
    return s!"{size}:{hex (oidEncoderEncode args (List.replicate (size+extra) 250))}"
  let headerSize :: tail := args | throw (IO.userError "expected header length")
  let header := tail.take headerSize
  let children ← chunks (tail.drop headerSize) tail.length
  let natural := multiEncoderLen children
  let sorted := setEncoderLen children
  let combined := children.flatten
  let tagged := taggedEncoderLen header combined
  let dst := List.replicate (natural.1+extra) 250
  let taggedDst := List.replicate (tagged.1+extra) 250
  return s!"{describe natural (multiEncoderEncode children dst)}|{describe sorted (setEncoderEncode children dst)}|{describe tagged (taggedEncoderEncode header combined taggedDst)}"
