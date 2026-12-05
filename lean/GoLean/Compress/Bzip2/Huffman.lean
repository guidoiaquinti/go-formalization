namespace GoLean.Compress.Bzip2

inductive HuffmanTree where
  | leaf (symbol : Nat)
  | fork (zero one : HuffmanTree)

abbrev HuffmanCodes := List (Nat × Nat)

private def build (codes : HuffmanCodes) (remaining : Nat) : Except String HuffmanTree :=
  match remaining with
  | 0 => .error "equal symbols in Huffman tree"
  | remaining + 1 => do
    if codes.length < 2 then throw "empty Huffman tree"
    let (zero, one) := codes.span (fun code => (code.1 &&& (1 <<< remaining)) == 0)
    let child := fun entries => match entries with
      | [(_, symbol)] => pure (HuffmanTree.leaf symbol)
      | _ => build entries remaining
    if zero.isEmpty then build one remaining
    else if one.isEmpty then build zero remaining
    else return .fork (← child zero) (← child one)

/-- Go 1.27.0, src/compress/bzip2/huffman.go:160–224.
Node indices and partially allocated nodes on failure are abstracted. -/
def buildHuffmanNode (codes : HuffmanCodes) : Except String HuffmanTree := build codes 32

/-- Go 1.27.0, src/compress/bzip2/huffman.go:83–140.
Lengths are 1–32 with symbol indices representable as uint16. -/
def newHuffmanTree (lengths : List Nat) : Except String HuffmanTree :=
  if lengths.length < 2 then .error "too few symbols"
  else
    let sorted := lengths.zipIdx.mergeSort (fun a b =>
      a.1 < b.1 || (a.1 == b.1 && a.2 ≤ b.2))
    let (_, codes) := sorted.reverse.foldl (fun (word, codes) (length, symbol) =>
      ((word + (1 <<< (32 - length))) % (2^32), (word, symbol) :: codes)) (0, [])
    buildHuffmanNode (codes.mergeSort (fun a b => a.1 ≤ b.1))

/-- Go 1.27.0, src/compress/bzip2/huffman.go:39–79.
The bit source supplies booleans in read order and supplies zero on EOF. -/
def huffmanDecode (tree : HuffmanTree) (bits : List Bool) : Nat × Nat :=
  match tree with
  | .leaf symbol => (symbol, 0)
  | .fork zero one =>
    let (symbol, steps) := huffmanDecode (if bits.headD false then zero else one) bits.tail
    (symbol, steps + 1)
termination_by sizeOf tree
decreasing_by split <;> simp_wf <;> omega

theorem buildHuffmanNode_empty : buildHuffmanNode [] = .error "empty Huffman tree" := rfl
theorem newHuffmanTree_empty : newHuffmanTree [] = .error "too few symbols" := rfl
theorem huffmanDecode_one (zeroSymbol oneSymbol : Nat) :
    huffmanDecode (.fork (.leaf zeroSymbol) (.leaf oneSymbol)) [true] = (zeroSymbol, 1) := by
  simp [huffmanDecode]

end GoLean.Compress.Bzip2
