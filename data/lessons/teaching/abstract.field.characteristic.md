# Characteristic of a Field

**Characteristic:** The characteristic of a field $F$ is the least positive integer $n$ with $n \cdot 1 = 0$, if such an $n$ exists, and otherwise it is 0. Here $n \cdot 1$ means $1 + 1 + \cdots + 1$ with $n$ terms.

## Repeatedly adding the identity

The decisive point is that the definition adds copies of 1, not arbitrary elements. If no positive number of copies of 1 sums to 0, the field has characteristic 0; that is the case for $Q$, $R$, $C$ and every field containing $Q$. If some number does sum to zero, the least such number must be prime: if $n = ab$ with both factors smaller, then $(a \cdot 1)(b \cdot 1) = 0$, which a field cannot have with both factors nonzero.

## Prime fields and their characteristic

A field of characteristic $p$ contains a copy of $Z_p$ as its prime subfield, obtained by sending $k$ to $k \cdot 1$. A field of characteristic 0 contains a copy of $Q$. The characteristic is therefore either 0 or a prime, never a composite number.

## Worked: F_9 has characteristic 3, not 9

The field $F_9$ has $9 = 3^2$ elements.

1. It contains $F_3$ as its prime subfield, and $1 + 1 + 1 = 0$ in $F_3$.
2. No smaller positive number of copies of 1 sums to zero.
3. So the characteristic is 3, while the order of the field is 9.

Order and characteristic are different invariants: every finite field has order $p^n$ and characteristic $p$, and the exponent $n$ does not appear in the characteristic.

## Theorem (The prime subfield)

Every field has characteristic $0$ or a prime $p$. In characteristic $p$, $(x + y)^p = x^p + y^p$ and the Frobenius map $x \mapsto x^p$ is an injective endomorphism.

## Proof

The characteristic is the kernel of $\mathbb{Z} \to K$, an ideal, hence $0$ or $p\mathbb{Z}$; if $p$ were composite, say $p = ab$, then $ab\cdot1 = 0$ with both factors nonzero in a field of characteristic $p$, impossible for a domain. For the binomial expansion, all intermediate binomial coefficients $\binom{p}{k}$ are divisible by $p$ for $1 \le k \le p-1$, since $p$ divides the numerator and not the denominator, so they vanish in $K$. Injectivity follows because a field has no zero divisors and $x^p = 0$ implies $x = 0$.

## Worked example

Compute in $\mathbb{F}_3$: expand $(a + b)^3$.

**Step 1.** $\binom{3}{1} = 3 \equiv 0$ and $\binom{3}{2} = 3 \equiv 0$.

**Step 2.** So $(a+b)^3 = a^3 + b^3$.

**Step 3.** Check with $a = 1, b = 1$: $(2)^3 = 8 \equiv 2$ and $1 + 1 = 2$.

**Answer.** $(a+b)^3 = a^3 + b^3$ in characteristic $3$.

**Check.** Both sides give $2$ at $a = b = 1$, confirming the collapse of the middle terms.

### Counterexample

The freshman's dream fails in characteristic zero, and applying it there is a standard error. In $\mathbb{Q}$ take $a = b = 1$: $(1+1)^2 = 4$ while $1^2 + 1^2 = 2$. The binomial coefficient $\binom{2}{1} = 2$ is nonzero, so the cross term survives, and the identity is specific to characteristic $p$.
