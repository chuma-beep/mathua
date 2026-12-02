# Euclidean Domains

**Euclidean domain:** An integral domain $R$ is Euclidean if there is a function $N$ from its nonzero elements to the nonnegative integers such that for any $a$ and any nonzero $b$ there are $q$ and $r$ with $a = qb + r$, where $r = 0$ or $N(r) < N(b)$. The function $N$ is the Euclidean function.

## Division with a smaller remainder

The whole content is the inequality: the remainder is either zero or strictly smaller than the divisor as measured by $N$. In the integers $N$ is the absolute value, and in a polynomial ring $N$ is the degree. In both, repeatedly replacing $a$ by the remainder against $b$ must terminate, because $N$ takes values in the nonnegative integers and strictly decreases at each step.

## Worked: the integers and F[x]

1. In $Z$, divide 17 by 5: $17 = 3 \cdot 5 + 2$, and $|2| < |5|$.
2. In $F[x]$ for a field $F$, divide $x^3 + 1$ by $x + 1$: $x^3 + 1 = (x^2 - x + 1)(x + 1) + 0$, a zero remainder.
3. Repeating the step computes a greatest common divisor, which is the single generator of the ideal $(a, b)$.

## Euclidean implies PID implies UFD

Every ideal of a Euclidean domain is principal: choose an element of the ideal of least $N$, and division forces a zero remainder. A principal ideal domain has unique factorisation, because in a PID an irreducible element is prime. The reverse implications fail: $Z[x]$ is a UFD but not a PID, and $Z[\sqrt{-5}]$ is not even a UFD.

## Theorem (Euclidean domains are PIDs)

Let $R$ be an integral domain with a Euclidean function $N : R \setminus \{0\} \to \mathbb{N}$ such that for $a, b \ne 0$ there are $q, r$ with $a = qb + r$ and either $r = 0$ or $N(r) < N(b)$. Then $R$ is a principal ideal domain.

## Proof

Let $I \ne 0$ be an ideal and choose $b \in I$ with $N(b)$ minimal, possible by well ordering. For $a \in I$, division gives $a = qb + r$ with $r = 0$ or $N(r) < N(b)$. But $r = a - qb \in I$, so the second alternative contradicts minimality. Hence $r = 0$ and $a \in (b)$, so $I = (b)$.

## Worked example

Run the Euclidean algorithm in $\mathbb{Z}[i]$ with the norm $N(a+bi) = a^2 + b^2$.

**Step 1.** Divide $7 + 3i$ by $2 + i$: $(7+3i)(2-i)/5 = (17 - i)/5$, rounding gives $q = 3 + 0i$ and $r = 1 + i$.

**Step 2.** Divide $2 + i$ by $1 + i$: quotient $(3+i)/2$ rounds to $1 + i$ with $r = -i$.

**Step 3.** Divide $1+i$ by $-i$: exactly $-1 + i$, remainder $0$.

**Answer.** The gcd is the last nonzero remainder up to units, here $1$, so $7+3i$ and $2+i$ are coprime.

**Check.** $N(1+i) = 2 < N(2+i) = 5$ and $N(-i) = 1 < 2$, so the norms decrease as the algorithm requires.

### Counterexample

Not every PID admits a Euclidean function, so the converse fails. The ring $\mathbb{Z}[(1+\sqrt{-19})/2]$ is a PID but has no Euclidean function; the obstruction is arithmetic, since a Euclidean domain must have units mapping onto a set that separates all classes. The implication Euclidean $\Rightarrow$ PID is sharp, and using it backwards produces false claims.
