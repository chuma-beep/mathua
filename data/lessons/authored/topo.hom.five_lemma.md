# The five lemma

The five lemma says that in a commutative diagram with exact rows, four isomorphisms force the fifth. It is the standard shortcut for proving that an induced map is an isomorphism.

## The shape

The diagram has five columns. Two exact rows and five vertical maps form the setting of the lemma.

## The hypothesis

Four of the five vertical maps must be isomorphisms. The two outer ones and the two adjacent to the middle are enough.

## The conclusion

The middle vertical map is then an isomorphism. The lemma is applied most often to a map of long exact sequences induced by a continuous map.

To check your understanding, count the columns, count the assumed isomorphisms and conclude the middle map.

Four known isomorphisms determine the fifth.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (five lemma).** Consider a commutative diagram with exact rows

```
A --> B --> C --> D --> E
|     |     |     |     |
v     v     v     v     v
A'--> B'--> C'--> D'--> E'
```

If the four outer vertical maps `A -> A'`, `B -> B'`, `D -> D'`, `E -> E'` are
isomorphisms, then the middle map `C -> C'` is an isomorphism.

## Proof

Write `g : C -> C'`. *Injectivity.* Let `g(c) = 0`. Map `c` into `D`; the image
dies in `D'` because the right square commutes and `g(c) = 0`, so by injectivity of
`D -> D'` the class of `c` is zero in `D`, that is, `c` comes from `B`. Say
`c = beta(b)`. Then `beta'(g_B(b)) = g(beta(b)) = 0`, so `g_B(b)` lies in
`ker beta' = im alpha'`, and there is `a'` with `alpha'(a') = g_B(b)`. Since
`A -> A'` is onto, `a' = g_A(a)`, so `g_B(b - alpha(a)) = 0`, hence
`b - alpha(a) = 0` by injectivity of `B -> B'`, and `c = beta(alpha(a)) = 0`.

*Surjectivity.* Let `c'` be in `C'`. Push it to `D'`; since `D -> D'` is onto,
`d'(c') = g_D(d)` for some `d`. Then `e'(delta(d)) = gamma'(d'(c'))` and
`gamma'(c') = 0`, so `delta(d)` lies in `ker e' = im delta`, giving `delta(d) =
delta(beta(b))` for some `b`. Now `c' - beta'(g_B(b))` maps to zero in `D'`, so it
lies in `im beta'`, say `beta'(c_0)`; and `c_0 = g_C(c_1)`, so
`c' = beta'(g_B(b) + c_0) = g_C(beta(b) + c_1)`.

Both halves are pure chasing; no hypotheses beyond exactness and commutativity.

## Worked example

Take rows `0 -> Z -> Z + Z -> Z -> 0` on both levels, with `beta(a,b) = (a+b, b)`
and the outer maps the identity.

**Step 1.** Row exactness: the first map sends `n` to `(n,0)`; its image is the
kernel of `(a,b) -> b`. The second map is onto.

**Step 2.** `beta` has determinant `1`, so it is an isomorphism with inverse
`(u,v) -> (u-v, v)`. Five lemma: the middle map must be an isomorphism, and indeed
it is, while the outer maps are identities.

**Step 3.** Check that the squares commute: `beta(n,0) = (n,0)` matches the first
column, and `(a+b,b) -> b` matches the third column.

**Answer.** The middle map is an isomorphism, consistent with the lemma.

**Check.** Compose `beta` with its inverse: `(u-v+v, v) = (u,v)`.

### Counterexample

The lemma needs **four** outer isomorphisms, and both squares must commute. Drop
`D` and `E` and use the three-column diagram with rows
`0 -> Z --(times 2)--> Z -> Z/2 -> 0` and `0 -> Z --(times 2)--> Z -> Z/4 -> 0`,
vertical maps `identity`, `identity`, and the inclusion `Z/2 -> Z/4`. The left and
middle maps are isomorphisms, but `Z/2 -> Z/4` is not: the missing surjectivity is
exactly the hypothesis the five lemma supplies through `D` and `E`. If instead the
middle vertical map is set to `times 3`, the left square fails to commute, and the
lemma says nothing — which is why a "proof" that only inspects the rows is
worthless.
