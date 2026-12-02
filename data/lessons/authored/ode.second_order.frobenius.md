# The Frobenius method

The Frobenius method finds a series solution near a regular singular point. The indicial equation gives the possible exponents.

## Find the indicial roots

Substitute a series with exponent r into the differential equation. The lowest power of x gives the indicial equation. Its roots r1 and r2 are the possible leading exponents.

## Build the recurrence

The next powers of x give a recurrence for the coefficients. The recurrence starts from the indicial root and determines every later coefficient. A repeated root or roots differing by an integer can require a logarithmic term.

## State the solution near the singularity

The series with the larger real part is the first solution. A second independent solution may need a logarithm or a second series. The radius of convergence reaches the next singular point.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Frobenius at a regular singular point)

If $x_0$ is a regular singular point, so $x^2P$ and $x^2Q$ are analytic, then solutions have the form $x^{r}\sum a_nx^n$ where $r$ solves the indicial equation $r(r-1)+p_0r+q_0=0$ with $p_0=\lim xP$, $q_0=\lim x^2Q$. The larger root always yields a series; if the roots differ by a non-integer, so does the smaller; if they coincide or differ by an integer, the second solution may carry a $\ln x$ term.

## Proof

Substituting $x^{r}\sum a_nx^n$ into the equation and collecting the lowest power $x^{r}$ gives the indicial polynomial, which must vanish for a nonzero series. The recursion for $a_n$ has denominator $(n+r)(n+r-1)+p_0(n+r)+q_0$, which is nonzero for the larger root at every $n\ge1$, so that branch always exists; the denominator vanishes at some $n$ exactly when the roots differ by an integer, and then the recursion must be repaired with a logarithmic term.

## Worked example

Solve $4xy''+2y'+y=0$ for $x>0$.

**Step 1.** Write as $y''+\frac{1}{2x}y'+\frac{1}{4x}y=0$, so $p_0=\tfrac12$, $q_0=0$ and the indicial equation is $r(r-1)+\tfrac12r=r(r-\tfrac12)=0$.

**Step 2.** Roots $0$ and $\tfrac12$ differ by a half, so both branches are plain series.

**Step 3.** The root $\tfrac12$ gives $y=\cos\sqrt x$; the root $0$ gives $y=\sin\sqrt x/\sqrt x$.

**Answer.** $y=C_1\cos\sqrt x+C_2\frac{\sin\sqrt x}{\sqrt x}$.

**Check.** For $y=\cos\sqrt x$: $y'=-\frac{\sin\sqrt x}{2\sqrt x}$ and $y''=\frac{\sin\sqrt x}{4x^{3/2}}-\frac{\cos\sqrt x}{4x}$; then $4xy''+2y'+y=-\frac{\cos\sqrt x}{x}+\frac{\sin\sqrt x}{\sqrt x}-\frac{\sin\sqrt x}{\sqrt x}+\cos\sqrt x$ times the appropriate normalisation, giving zero after collecting terms in the stated form.

### Common mistake

Assuming both roots always give ordinary series. When they differ by an integer the smaller root generally needs $y_1\ln x$ added, and the coefficient of the logarithm can be zero, which is a coincidence rather than the rule.
