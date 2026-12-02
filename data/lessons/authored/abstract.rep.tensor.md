# Tensor products of representations

The tensor product of two representations is again a representation. Its character is the pointwise product of the characters.

## Definition

The group acts diagonally on the tensor product, and dimensions multiply.

## Characters

The character of a tensor product is the product of the two characters.

## Symmetric and exterior

For a representation of dimension \(n\), the symmetric square has dimension \(n(n+1)/2\) and the exterior square has dimension \(n(n-1)/2\).

To check your understanding, act diagonally, evaluate both and count symmetric pairs.

Tensor products build new representations from old ones.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Characters of tensor products)

For representations $V, W$ of $G$, the tensor product $V \otimes W$ is a representation with character $\chi_{V\otimes W}(g) = \chi_V(g)\chi_W(g)$. If $V$ and $W$ are irreducible, their tensor product decomposes with multiplicities given by the inner products of the product character with the irreducibles.

## Proof

Choose bases and let $A = \rho_V(g)$, $B = \rho_W(g)$. On the basis $v_i \otimes w_j$ the action is $A \otimes B$, whose trace is $\operatorname{tr}(A)\operatorname{tr}(B)$ because the diagonal entries are the products $A_{ii}B_{jj}$ and summing over pairs factors. The multiplicity statement is then the usual character inner product applied to the product function.

## Worked example

Decompose the tensor square of the standard representation of $S_3$.

**Step 1.** The standard character is $(2, 0, -1)$, so its square is $(4, 0, 1)$.

**Step 2.** Inner products: with the trivial character $(4 + 0 + 2)/6 = 1$; with the sign $(4 + 0 + 2)/6 = 1$; with the standard $(8 + 0 - 2)/6 = 1$.

**Step 3.** The dimensions $1 + 1 + 2 = 4$ match $\dim(V \otimes V)$.

**Answer.** $V \otimes V \cong 1 \oplus \text{sign} \oplus V$.

**Check.** The symmetric square is $1 \oplus V$ of dimension $3$ and the exterior square is the sign, consistent with $\binom{3}{2} = 3$ and $\binom{3}{1} = 3$.

### Counterexample

The tensor product of two irreducibles need not be irreducible, and assuming it is gives wrong dimension counts. For $S_3$ the tensor square above splits into three pieces, and the product character has norm $(16 + 0 + 4)/6 = 10/3$, not an integer — a signal that the character is not a genuine character of a representation, which it is not, because the tensor square of a real character still needs the correct inner product. The norm computation must use the actual values, and misreading it as $1$ would be an error.
