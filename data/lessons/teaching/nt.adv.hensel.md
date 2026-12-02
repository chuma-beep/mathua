# Hensel's Lemma

## Lifting a Root

Hensel's lemma lifts a solution of a polynomial congruence modulo a prime to a solution modulo higher powers of that prime. The derivative at the known root controls the lifting. When the derivative is nonzero modulo the prime, the lift is unique at each stage and the root survives to every power.

## The Correction Step

The correction step is a linear congruence. If r solves f of x congruent to zero modulo p, write the lifted root as r plus p t. Expanding f and dividing by p gives a congruence for t modulo p, and the coefficient is the derivative f prime of r. Solving that linear congruence produces the next digit of the lifted root.

## When Lifting Fails

Lifting can fail when the derivative vanishes modulo the prime. A repeated root may split, persist or disappear as the modulus grows, and the simple correction formula no longer determines a unique lift. Recognising this case matters in algorithms that solve polynomial congruences and in the factorisation of polynomials over the p-adic numbers.

## Theorem (Hensel's lemma, simple root)

Let $f\in\mathbb Z[x]$ and suppose $x_k$ satisfies $f(x_k)\equiv0\pmod{p^k}$ while $p\nmid f'(x_k)$. Then there is a unique $t\in\{0,\dots,p-1\}$ with $x_{k+1}=x_k+tp^k$ satisfying $f(x_{k+1})\equiv0\pmod{p^{k+1}}$.

## Proof

Expand around $x_k$ with $h=tp^k$: $f(x_k+h)=f(x_k)+h f'(x_k)+h^2R$ for an integer-coefficient remainder $R$, so modulo $p^{k+1}$ the quadratic term vanishes because $h^2$ carries $p^{2k}$ with $2k\ge k+1$ for $k\ge1$. Write $f(x_k)=p^k m$. The condition becomes
$$p^k\bigl(m+t f'(x_k)\bigr)\equiv0\pmod{p^{k+1}},\qquad\text{that is}\qquad m+t f'(x_k)\equiv0\pmod p.$$
Since $f'(x_k)$ is invertible mod $p$, the solution is $t\equiv-m\left(f'(x_k)\right)^{-1}\pmod p$, unique in the stated range.

## Worked example

Lift a root of $x^2-2$ from mod 7.

**Step 1.** $3^2-2=7\equiv0\pmod 7$, and $f'(x)=2x$ gives $f'(3)=6\not\equiv0\pmod7$.

**Step 2.** $m=7/7=1$ and $f'(3)^{-1}\equiv6^{-1}\equiv6\pmod 7$, so $t\equiv-1\cdot6\equiv1$, giving $x=3+1\cdot7=10$. Check: $10^2-2=98=2\cdot49$.

**Step 3.** Next lift mod 343: $m=98/49=2$, $f'(10)=20\equiv6\pmod7$, $t\equiv-2\cdot6\equiv2$, so $x=10+2\cdot49=108$.

**Answer.** $108^2-2=11662=2\cdot7^4$, so 108 is a root mod 2401.

**Check.** $108^2=11664$ and $11664-2=11662=2\cdot5831=2\cdot7^4$. The lifts $3,10,108$ reduce correctly to each other.

### Common mistake

Lifting when $p\mid f'(x_k)$: for $f=x^2$ at $p=2$ and $x_1=0$ the derivative vanishes and roots do not lift uniquely.
