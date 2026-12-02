# Shamir secret sharing

Secret sharing splits a secret into shares so that any threshold of them reconstructs it. Shamir's scheme uses polynomial interpolation modulo a prime.

## The polynomial

A random polynomial of degree one less than the threshold hides the secret in its constant term. Fewer than threshold shares leave every constant term possible.

## Interpolation

Any threshold shares determine the polynomial uniquely. Lagrange interpolation evaluates it at zero without recovering the other coefficients.

## The prime

All arithmetic happens modulo a prime larger than the secret and the share indices. Inverses exist because every nonzero residue is a unit.

To check your understanding, choose the degree, take threshold shares and pick a large prime.

Shamir sharing is interpolation in disguise, and the threshold is exactly the number of points that pins down a polynomial.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Shamir's threshold scheme is perfect)

Let $p$ be prime, $t\le n$, and let $f$ be a uniformly random polynomial of degree $t-1$ over $\mathbb F_p$ with $f(0)=s$. Shares are $(i,f(i))$ for $i=1,\dots,n$. Then any $t$ shares determine $s$ uniquely, and any $t-1$ shares reveal nothing: for every candidate $s'$ there is a polynomial of degree $t-1$ through those shares with $f(0)=s'$.

## Proof

**Reconstruction.** Given $t$ distinct points $(x_i,y_i)$, Lagrange interpolation gives a unique polynomial of degree $\le t-1$ through them, and $s=f(0)$ is its value at the origin.

**Perfectness.** Fix $t-1$ points $(x_i,y_i)$ with $x_i\ne0$ and fix any candidate $s'$. The $t$ conditions "$f(0)=s'$ and $f(x_i)=y_i$" form a Vandermonde system in the $t$ coefficients, whose determinant $\prod_{i<j}(x_i-x_j)\cdot\prod_i x_i$ is nonzero, so exactly one polynomial satisfies it. Each candidate secret is therefore consistent with exactly one polynomial, and since the coefficients were uniform, all candidates are equally likely.

## Worked example

Share the secret $s=7$ in a $2$-of-$3$ scheme over $\mathbb F_{23}$ with $f(x)=7+5x$.

**Step 1.** Shares: $f(1)=12$, $f(2)=17$, $f(3)=22$.

**Step 2.** Reconstruct from shares $1$ and $3$: the line through $(1,12)$ and $(3,22)$ has slope $(22-12)/(3-1)=10/2=5$, since $2^{-1}=12$ mod $23$ and $10\cdot12=120\equiv5$.

**Step 3.** Then $f(0)=12-5\cdot1=7$.

**Answer.** $s=7$, recovered from two shares.

**Check.** The third share is consistent: $f(2)=7+10=17$. A single share, say $(3,22)$, is compatible with every secret $s'$, since $f(x)=s'+\bigl((22-s')/3\bigr)x$ is a valid degree-1 polynomial for each of the $23$ choices.

### Common mistake

Using integer arithmetic instead of arithmetic in a field. Sharing over $\mathbb Z$ fails because a single share can often be rounded toward a bound on $s$; the scheme needs $p$ prime and all operations mod $p$. The second error is handing out shares with $x_i=0$, which publishes the secret directly.
