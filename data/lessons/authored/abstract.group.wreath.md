# Wreath products

Wreath products studies a wreath product combines a base group of coordinatewise symmetries with a permutation group that moves the coordinates. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Order of a wreath product

Order of a wreath product starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Size of the base group

Size of the base group carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Permutation action on coordinates

Permutation action on coordinates interprets the result and checks it against the definition. Compare with a second example and state what the answer means in wreath products.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Order and structure of the wreath product)

For groups $H$ and $G$ with $G$ acting on a finite set $\Omega$ of size $n$, the wreath product $H \wr G$ has order $|H|^n |G|$ and is the semidirect product $H^n \rtimes G$, with $G$ permuting the factors.

## Proof

The base $H^n$ consists of functions $\Omega \to H$, with componentwise multiplication, so it has order $|H|^n$. The top group $G$ acts on the base by $(\sigma\cdot f)(\omega) = f(\sigma^{-1}\omega)$, which is an automorphism because multiplication is componentwise. The product set has $|H|^n|G|$ elements, the intersection is trivial, and the base is normal as the kernel of the projection to $G$.

## Worked example

Compute the order and describe $C_2 \wr S_3$.

**Step 1.** The base is $C_2^3$ of order $8$, the top $S_3$ of order $6$.

**Step 2.** The order is $8 \cdot 6 = 48$.

**Step 3.** The group is the symmetry group of the cube with the base flipping through the centre and the top permuting the three axes.

**Answer.** $|C_2 \wr S_3| = 48$, isomorphic to the full symmetry group $S_4 \times C_2$ of the cube.

**Check.** The cube has $48$ symmetries, and the coordinate description matches: $S_4$ permutes the four long diagonals and the central inversion gives the extra $C_2$.

### Counterexample

The wreath product is not the direct product, and the difference shows in the centre. $C_2 \wr C_2$ has order $8$ and is isomorphic to $D_4$, nonabelian, whereas $C_2 \times C_2 \times C_2$ has order $8$ and is abelian. The action of the top group on the base is what creates the noncommutativity, and ignoring it loses the structure.
