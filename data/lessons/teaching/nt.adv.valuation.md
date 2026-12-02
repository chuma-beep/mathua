# p-adic Valuations

## The p-adic Valuation

The p-adic valuation of an integer is the exponent of the prime p in its factorisation. It measures how divisible the integer is by p, and it turns multiplicative questions into additive ones. The valuation of a product is the sum of the valuations, and the valuation of a power is the exponent times the valuation.

## Valuations of Factorials

Valuations of factorials are computed by Legendre's formula. Count the multiples of p, then the multiples of p squared, then the multiples of p cubed, and add the quotients. The sum is finite because the powers eventually exceed the factorial argument, and it gives the exponent of p in n factorial.

## Valuations in Products

Valuations also control binomial coefficients and divisibility of products. The valuation of a quotient is the difference of the valuations, provided the denominator divides the numerator. This additive bookkeeping is the reason p-adic methods can replace ordinary size estimates in many divisibility arguments.

## Theorem (properties of the p-adic valuation)

For a prime $p$ and nonzero integers $x,y$: $v_p(xy)=v_p(x)+v_p(y)$ and $v_p(x+y)\ge\min\{v_p(x),v_p(y)\}$, with equality whenever $v_p(x)\ne v_p(y)$.

## Proof

Write $x=p^a u$, $y=p^b v$ with $p\nmid u$, $p\nmid v$. Then $xy=p^{a+b}uv$ and $p\nmid uv$, so $v_p(xy)=a+b$. For the sum, assume $a\le b$; then $x+y=p^a(u+p^{b-a}v)$, and the bracket is an integer, so $v_p(x+y)\ge a$. If $a<b$ the bracket is $u+p(\cdots)\equiv u\not\equiv0\pmod p$, so the valuation is exactly $a$.

## Worked example

**Step 1.** $v_2(12)=2$ since $12=4\cdot3$, and $v_2(10)=1$.

**Step 2.** Product: $v_2(12\cdot10)=2+1=3$, and indeed $120=8\cdot15$.

**Step 3.** Sum with unequal valuations: $12+10=22=2\cdot11$, so $v_2=1=\min\{2,1\}$.

**Step 4.** Sum with equal valuations: $6+10=16$, so $v_2=4>\min\{1,1\}=1$.

**Answer.** The product rule gives 3, and the sum rule gives 1 and 4 in the two cases.

**Check.** $120/8=15$ is odd, $22/2=11$ is odd, and $16/16=1$ is odd, so no higher power of 2 divides any of them.

### Common mistake

Assuming equality always holds for sums. Steps 3 and 4 show that equal valuations can cancel and raise $v_p(x+y)$ above the minimum.
