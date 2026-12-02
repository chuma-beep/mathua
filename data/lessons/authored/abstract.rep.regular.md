# The regular representation

The regular representation lets a group act on its own group algebra. It contains every irreducible representation with multiplicity equal to its degree.

## Definition

The group acts on the group algebra by left multiplication, giving a representation of dimension equal to the group order.

## Decomposition

Each irreducible representation occurs with multiplicity equal to its degree.

## Trivial copy

The trivial representation occurs exactly once.

To check your understanding, take the group algebra, list irreducibles and find invariant vectors.

The regular representation is the universal source of all irreducibles.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Decomposition of the regular representation)

Over $\mathbb{C}$, the regular representation of $G$ decomposes as $\bigoplus_i (\dim V_i)\,V_i$, so its character is $|G|$ at the identity and $0$ elsewhere, and $\sum_i(\dim V_i)^2 = |G|$.

## Proof

The regular representation has a basis of group elements, and an element $g \ne e$ permutes them without fixed points, so its trace is $0$; the identity fixes everything, giving trace $|G|$. Decomposing into irreducibles with multiplicities $m_i = \langle\chi_{\mathrm{reg}},\chi_i\rangle = \frac{1}{|G|}|G|\chi_i(e) = \dim V_i$ gives the multiplicity formula, and evaluating at the identity gives the sum of squares.

## Worked example

Apply the formula to $S_3$.

**Step 1.** The irreducible dimensions are $1, 1, 2$.

**Step 2.** The sum of squares is $1 + 1 + 4 = 6$.

**Step 3.** So the regular representation is trivial $\oplus$ sign $\oplus$ two copies of the standard.

**Answer.** $\mathbb{C}S_3 \cong \mathbb{C} \oplus \mathbb{C} \oplus M_2(\mathbb{C})$, of dimension $6$.

**Check.** The dimensions add to $6$, and the matrix algebra contributes $2^2 = 4$, matching the two copies of the 2-dimensional module.

### Counterexample

The decomposition fails in positive characteristic, so the assumption $\operatorname{char} k \nmid |G|$ matters. Over $\mathbb{F}_2$ the group algebra of $C_2$ is indecomposable and not a sum of simple modules, and the dimension count $1^2 \ne 2$ shows the failure. In that case the regular module has a composition series with repeated trivial factor, not a direct sum.
