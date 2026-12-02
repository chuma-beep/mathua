# Solving exponential equations

## Equal bases

When both sides of an equation can be written as powers of the same base, the exponents must be equal:

\[
a^m = a^n \quad \text{implies} \quad m = n.
\]

So \(2^x = 32\) becomes \(2^x = 2^5\) and \(x = 5\). The step that makes it work is rewriting the constant as a power of the base, which is why the small powers are worth recognising rather than computing.

## Logarithms as the general tool

When the two sides do not share a base, take a logarithm: \(a^x = c\) gives \(x = \log_a c\). The logarithm is the inverse of the exponential, which is what lets it pull the exponent down to where it can be solved for.

Applying the same logarithm to both sides is legitimate because a logarithm is one-to-one, so the step neither introduces nor destroys a solution.

## Combining the rules

An equation such as \(2^{x+1} = 8^x\) is solved by writing both sides with base 2, which turns it into a linear equation. Solving an exponential equation usually means either reducing both sides to equal bases or isolating one exponential and taking a logarithm.

## Theorem (solving exponential equations)

If $a>0$ and $a\neq 1$, then $a^u=a^v$ if and only if $u=v$. Consequently an equation that can be reduced to $a^{g(x)}=c$ with $c>0$ is solved by $g(x)=\log_a c$, and an equation of the form $a^{g(x)}=a^{h(x)}$ is solved by $g(x)=h(x)$.

## Proof

If $a>1$ then $x\mapsto a^x$ is strictly increasing, because for $u<v$ we have $a^v-a^u=a^u(a^{v-u}-1)>0$; if $0<a<1$ it is strictly decreasing by the same computation with the sign reversed. A strictly monotone function is injective, so $a^u=a^v$ forces $u=v$. Conversely $u=v$ plainly gives equal powers. Applying $\log_a$, which is the inverse of $x\mapsto a^x$ on $(0,\infty)$, to both sides of $a^{g(x)}=c$ gives $g(x)=\log_a c$, and this is legitimate only when $c>0$, since the range of $a^x$ is $(0,\infty)$.

## Worked example

Solve $3\cdot 2^{x-1}-5=19$.

**Step 1.** Add 5: $3\cdot 2^{x-1}=24$.

**Step 2.** Divide by 3: $2^{x-1}=8$.

**Step 3.** Write 8 as a power of 2: $2^{x-1}=2^3$.

**Step 4.** Equal exponents: $x-1=3$, so $x=4$.

**Answer.** $x=4$.

**Check.** $3\cdot 2^{3}-5=3\cdot 8-5=19$.

### Common mistake

Taking logarithms of each term instead of each side, for instance writing $\log(3\cdot2^{x-1})=\log 19$ and then $\log 3+\log 2^{x-1}=\log 19$ but dropping the factor 3 afterwards. Isolate the exponential first; a sum of terms cannot be logged term by term.
