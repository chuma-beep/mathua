# The rational-root theorem

## Where the candidates come from

If a polynomial with whole-number coefficients has a rational root, then in lowest terms that root has the form

\[
\pm\frac{\text{a divisor of the constant term}}{\text{a divisor of the leading coefficient}}.
\]

Both the numerator and the denominator are constrained, which is what makes the list finite. A polynomial whose leading coefficient is 1 has only the divisors of its constant term to test.

## Counting the candidates

The number of candidates is the number of divisors of the constant term times the number of divisors of the leading coefficient, and then doubled for the two signs.

For a leading coefficient of 2 and a constant term of 12 the divisor counts are 2 and 6, so there are \(2 \times 6 = 12\) candidates before the signs are added.

## What it is and is not

The theorem gives candidates, not roots: a candidate may fail, and a polynomial with no rational root still has a full list of candidates that all fail. It also says nothing about irrational or complex roots, so a cubic can have three real roots and no rational one.

The practical use is to reduce an unbounded search to a short list, and then test that list by substitution, which is where the remainder theorem does the work.

## Theorem (rational root theorem)

Let $p(x) = a_nx^n + \cdots + a_0$ have integer coefficients with $a_n \neq 0$ and $a_0 \neq 0$. If $p$ has a rational root $r/s$ in lowest terms, then $r \mid a_0$ and $s \mid a_n$.

## Proof

Substitute and clear denominators: $a_n r^n + a_{n-1}r^{n-1}s + \cdots + a_0 s^n = 0$. The left side is an integer equation. Reducing it modulo $s$ leaves $a_n r^n \equiv 0 \pmod s$; since $\gcd(r,s)=1$, this forces $s \mid a_n$. Reducing modulo $r$ leaves $a_0 s^n \equiv 0 \pmod r$, which forces $r \mid a_0$.

## Worked example

**Step 1.** Factor $p(x) = 2x^3 - 3x^2 - 8x + 12$. Here $a_0 = 12$ and $a_n = 2$, so any rational root is $\pm 1, \pm 2, \pm 3, \pm 4, \pm 6, \pm 12$ over $1$ or $2$.

**Step 2.** Test the simplest candidate $x=2$: $16 - 12 - 16 + 12 = 0$, so $x-2$ is a factor.

**Step 3.** Divide out: $2x^3 - 3x^2 - 8x + 12 = (x-2)(2x^2 + x - 6)$.

**Step 4.** Factor the quadratic: $2x^2 + x - 6 = (2x-3)(x+2)$.

**Answer.** $p(x) = (x-2)(2x-3)(x+2)$, with roots $2,\ \tfrac32,\ -2$.

**Check.** The roots multiply to $2 \cdot \tfrac32 \cdot (-2) = -6 = -a_0/a_n$, and they sum to $\tfrac32$, matching $-a_{n-1}/a_n = \tfrac32$.

### Common mistake

Testing only integer candidates and declaring the polynomial irreducible. With a leading coefficient of $2$ the fraction $\tfrac32$ is a genuine root, and it only appears when the divisors of $a_n$ are included.
