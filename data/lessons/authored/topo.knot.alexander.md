# The Alexander polynomial

The Alexander polynomial is a Laurent polynomial invariant of a knot. It is defined up to multiplication by a power of the variable, and its degree bounds the Seifert genus.

## The degree

The trefoil has Alexander polynomial \(t^2 - t + 1\), of degree two. The degree equals twice the Seifert genus.

## Evaluation at one

Every Alexander polynomial satisfies \(\Delta(1) = \pm 1\). The absolute value is one for every knot.

## Torus knots

The torus knot \(T(p,q)\) has Alexander polynomial of degree \((p-1)(q-1)\). The trefoil gives degree two.

To check your understanding, read the polynomial degree, evaluate at one and multiply the shifted parameters.

The Alexander polynomial is the classical computable knot invariant.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Let $V$ be a Seifert matrix of a knot $K$ of size $2g$. Then
$$\Delta_K(t) = \det(V - tV^{\mathsf T})$$
satisfies $\Delta_K(1) = \pm 1$ and $\Delta_K(t) \doteq \Delta_K(t^{-1})$ (equality up to
multiplication by $\pm t^k$), and for a connected sum $\Delta_{K_1 \# K_2} = \Delta_{K_1}\Delta_{K_2}$.

## Proof

*Value at $1$.* $\Delta_K(1) = \det(V - V^{\mathsf T})$. The matrix $V - V^{\mathsf T}$ represents
the intersection form on $H_1(\Sigma)$ for the Seifert surface $\Sigma$. That form is
skew-symmetric and unimodular on a surface with one boundary component (a basis of simple closed
curves pairs integrally and the matrix has determinant $\pm 1$). Hence $\Delta_K(1) = \pm 1$.

*Symmetry.* Using $\det(M) = \det(M^{\mathsf T})$ and pulling out scalars,
$$\Delta_K(t) = \det(V - tV^{\mathsf T}) = \det(-t)\det(V^{\mathsf T} - t^{-1}V)
= (-t)^{2g}\Delta_K(t^{-1}),$$
and $(-t)^{2g} = t^{2g}$, so the two sides agree up to the allowed factor.

## Worked example

Compute $\Delta$ for the trefoil from the Seifert matrix $V = \begin{pmatrix} -1 & 1 \\ 0 & -1\end{pmatrix}$.

**Step 1.** $V - tV^{\mathsf T} = \begin{pmatrix} -1 & 1 \\ 0 & -1\end{pmatrix} - t\begin{pmatrix} -1 & 0 \\ 1 & -1\end{pmatrix} = \begin{pmatrix} t - 1 & 1 \\ -t & t - 1\end{pmatrix}$.

**Step 2.** Determinant: $(t-1)^2 - (1)(-t) = t^2 - 2t + 1 + t = t^2 - t + 1$.

**Step 3.** $\Delta(1) = 1 - 1 + 1 = 1$, so the unit condition holds.

**Answer.** $\Delta_{\text{trefoil}}(t) = t^2 - t + 1$.

**Check.** The degree is $2 = 2g$ with $g = 1$, matching Seifert's algorithm; the polynomial is
palindromic up to sign ($t^2\Delta(1/t) = 1 - t + t^2$), as symmetry requires.

### Counterexample

$\Delta$ does not determine the knot. The Kinoshita–Terasaka knot and the Conway knot both have
$\Delta(t) = 1$, exactly like the unknot, yet neither is trivial. Any argument of the form
"$\Delta = 1$, therefore unknot" is therefore invalid, and $\Delta$ cannot certify knottedness in
general.
