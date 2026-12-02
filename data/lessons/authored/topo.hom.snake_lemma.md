# The snake lemma

The snake lemma produces a connecting homomorphism from a commutative diagram with exact rows. The connecting map measures the obstruction to completing the diagram.

## The connecting map

The snake lemma yields one connecting homomorphism for a diagram of three columns. It maps the kernel of the right vertical map to the cokernel of the left one.

## The exact sequence

The six-term sequence runs through kernels, the middle group and cokernels. It has six terms and five maps.

## The alternating count

In the finite-rank case the alternating sum of the six ranks is zero. That identity is the reason the connecting map preserves Euler characteristics.

To check your understanding, count the connecting maps, count the terms and alternate the six ranks.

The snake lemma is the diagram chase that builds a long exact sequence.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (snake lemma).** Let

```
        A --a--> B --b--> C --> 0
        |        |        |
       a'       b'       c'
        v        v        v
  0 --> A' --a''-> B' --b''-> C'
```

be a commutative diagram with exact rows and exact columns. Then there is an exact
sequence

  `ker a' -> ker b' -> ker c' --delta--> coker a' -> coker b' -> coker c'`.

## Proof

Define `delta(z)` for `z` in `ker c'`. Since `b` is onto, choose `y` in `B` with
`b(y) = z`. Then `b''(b'(y)) = c'(b(y)) = c'(z) = 0`, so `b'(y)` lies in
`ker b'' = im a''`, and there is a unique `x` in `A'` with `a''(x) = b'(y)`. Set
`delta(z) = [x]` in `coker a'`.

*Well defined.* If `b(y_1) = b(y_2) = z`, then `y_1 - y_2` lies in `ker b = im a`,
say `a(w)`. Then `b'(y_1) - b'(y_2) = b'(a(w)) = a''(a'(w))`, so the two lifts
differ by an element of `im a'` and give the same class.

*Exactness at `ker c'`.* `delta(z) = 0` means `x = a'(w)`, and then `y - a(w)` lies
in `ker b'` and still maps to `z`. Conversely a class coming from `ker b'` lifts
with `x = 0`. The three remaining spots are the same element chase.

## Worked example

Rows `0 -> Z --(times 2)--> Z --pi--> Z/2 -> 0` on top and
`0 -> Z --(identity)--> Z -> 0 -> 0` below, with vertical maps `a' = times 2`,
`b' = identity` and `c' : Z/2 -> 0`.

**Step 1.** Commutativity: `a''(a'(n)) = 2n = b'(a(n))`; the right square commutes
because both composites are the zero map.

**Step 2.** Kernels are `0, 0, Z/2`; cokernels are `Z/2, 0, 0`.

**Step 3.** Compute `delta(1)`: lift `1` to `y = 1`, so `b'(y) = 1`, then solve
`a''(x) = 1` with `a''` the identity, giving `x = 1`. Hence `delta(1) = [1]`, the
nonzero class of `Z/2`.

**Answer.** `delta : Z/2 -> Z/2` is an isomorphism and the sequence
`0 -> 0 -> Z/2 --delta--> Z/2 -> 0 -> 0` is exact.

**Check.** Exactness at `ker c'` demands injectivity, and `delta(1) = [1]` is
nonzero; `coker a'` has two elements, so surjectivity follows too.

### Counterexample

The lemma needs an abelian category. For groups, take the exact sequence
`1 -> A_3 -> S_3 -> Z/2 -> 1` twice with all vertical maps the identity. Then the
"cokernel" of the left vertical map would be a quotient of `S_3` by a subgroup that
is not normal in general, which is only a pointed set, and the connecting map has
no homomorphism property. The chase above uses subtraction at every step, so it is
not available outside an additive category.
