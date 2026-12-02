# Holder's inequality

Holder's inequality bounds the integral of a product by the product of Lp and Lq norms. The exponents p and q are conjugate.

## The inequality

For conjugate exponents, the absolute value of the inner product is at most the product of the norms. For p equal to q equal to 2, it reduces to Cauchy-Schwarz. The dot product is the finite model.

## The equality case

Equality holds when one vector is a scalar multiple of the other. The scalar is the proportionality constant. This characterizes the extremal case.

## Conjugate exponents

The exponents satisfy one over p plus one over q equals one. For p equal to 2, q is also 2. The finite examples keep the calculations exact.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Hölder's inequality)

For $1 < p < \infty$ with $1/p + 1/q = 1$, and measurable $f, g$, $\int |fg| \le \|f\|_p \|g\|_q$.

## Proof

Young's inequality gives $ab \le a^p/p + b^q/q$ for $a, b \ge 0$, by convexity of the exponential. Apply it to $a = |f|/\|f\|_p$ and $b = |g|/\|g\|_q$ and integrate: $\int \frac{|fg|}{\|f\|_p\|g\|_q} \le \frac{1}{p} + \frac{1}{q} = 1$. Multiplying by $\|f\|_p\|g\|_q$ gives the result. The cases where a norm vanishes follow by scaling or are trivial.

## Worked example

Bound $\int_0^1 x^{1/2}\,dx$ by Hölder with $p = q = 2$.

**Step 1.** Write $x^{1/2} = x^{1/3} \cdot x^{1/6}$.

**Step 2.** $\|x^{1/3}\|_2 = \left(\int_0^1 x^{2/3}\right)^{1/2} = (3/5)^{1/2} \approx 0.775$ and $\|x^{1/6}\|_2 = (3/4)^{1/2} \approx 0.866$.

**Step 3.** The product is $0.671$, and the true integral is $2/3 = 0.667$.

**Answer.** Hölder gives $\int_0^1 x^{1/2}dx \le 0.671$, close to the exact value.

**Check.** Equality needs $|f|^p$ proportional to $|g|^q$, that is $x^{2/3}$ proportional to $x^{1/3}$, which fails, so the bound is strict, as observed.

### Counterexample

The conjugate relation $1/p + 1/q = 1$ cannot be dropped. With $p = q = 3$ and $f = g = 1$ on $[0,1]$, the inequality would read $1 \le 1\cdot 1$, which holds, but with $f = x^{-1/3}$ and $g = 1$ we get $\int |fg| = \int x^{-1/3} = 3/2$ while $\|f\|_3 = (\int x^{-1})^{1/3}$ diverges, so the right side is infinite and the inequality is vacuous; the informative failure is $p = 2$, $q = 3$ on $f = g = x^{-1/4}$, where $\int |fg| = \int x^{-1/2} = 2$ but $\|f\|_2\|g\|_3 = \sqrt2 \cdot (\int x^{-3/4})^{1/3}$ is finite and smaller than $2$.
