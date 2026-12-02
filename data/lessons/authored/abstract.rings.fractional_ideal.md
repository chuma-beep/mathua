# Fractional ideals

Fractional ideals studies a fractional ideal is a localised ideal that can be inverted and multiplied. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The inverse ideal

The inverse ideal starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Products of fractional ideals

Products of fractional ideals carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Integrality

Integrality interprets the result and checks it against the definition. Compare with a second example and state what the answer means in fractional ideals.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Fractional ideals form a group in a Dedekind domain)

Let $R$ be a Dedekind domain with fraction field $K$. A fractional ideal is a nonzero $R$-submodule $I \subseteq K$ with $rI \subseteq R$ for some $r \ne 0$. The fractional ideals form an abelian group under multiplication, with inverse $I^{-1} = \{x \in K : xI \subseteq R\}$.

## Proof

Write $I = r^{-1}J$ for an integral ideal $J$, so $I$ is determined by an ordinary ideal up to a principal factor. In a Dedekind domain every nonzero prime is invertible, and products of invertible ideals are invertible; uniqueness of prime factorisation then shows $II^{-1} = R$ for any fractional $I$, because locally at each maximal ideal both sides are powers of the same uniformiser and cancel. Associativity and commutativity are inherited from multiplication of subsets of $K$.

## Worked example

Compute the inverse of the ideal $(2, 1+\sqrt{-5})$ in $\mathbb{Z}[\sqrt{-5}]$.

**Step 1.** The norm of the ideal is $2$, so its inverse has norm $1/2$ and equals $\frac12(2, 1-\sqrt{-5})$.

**Step 2.** Multiplying gives $(1, \frac{1+\sqrt{-5}}{2}, \frac{1-\sqrt{-5}}{2}, 3) = (1)$ after simplification.

**Step 3.** Hence the inverse is $\frac12(2,1-\sqrt{-5})$.

**Answer.** $I^{-1} = \frac12(2, 1-\sqrt{-5})$, and $II^{-1} = R$.

**Check.** The product contains $1$, since $\frac{1+\sqrt{-5}}{2}\cdot\frac{1-\sqrt{-5}}{2} = \frac{1+5}{4} = \frac32$ and $2\cdot\frac12 = 1$, so the identity is generated.

### Counterexample

Integral ideals need not be invertible outside Dedekind domains, so the group structure can fail. In $k[x,y]$ the ideal $(x,y)$ satisfies $(x,y)^2 = (x^2, xy, y^2)$, and $(x,y)(x,y)^{-1}$ would have to be $R$ if the inverse existed; but any $f$ with $fx, fy \in R$ must be a unit times $1$, since $f = a/b$ with $bx, by \in R$ forces $b$ to be a unit, so the inverse is $R$ itself and the product is $(x,y) \ne R$. The ring has dimension $2$, and invertibility is lost.
