# Factorisation algorithms

Integer factorisation has no known efficient classical algorithm. Practical methods exploit smooth numbers, cycles and algebraic relations.

## Trial division

Dividing by every prime up to the square root always works. Its cost grows exponentially in the number of digits, so it is only a first step.

## Fermat's method

Writing n as a difference of squares reveals a factor. The method is fast when the two factors are close, and slow when they are far apart.

## Modern methods

The quadratic sieve and the number field sieve collect congruences of squares. Their complexity is subexponential, which is why key sizes keep growing.

To check your understanding, divide by small primes, take the ceiling root and collect congruences.

Factorisation algorithms are searches for structure, and each one is fast on a different shape of input.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Fermat's method factors integers with close factors)

Let $n$ be odd with $n=ab$, $a\le b$. Then $n$ can be written as $u^{2}-v^{2}$ with $u=(a+b)/2$, $v=(b-a)/2$, and Fermat's method finds it after at most $\tfrac{a+b}{2}-\sqrt n$ trials of $u=\lceil\sqrt n\rceil,\lceil\sqrt n\rceil+1,\dots$

## Proof

Since $a$ and $b$ are odd, $u$ and $v$ are integers, and $u^{2}-v^{2}=(u-v)(u+v)=ab=n$. Conversely, if $n=u^{2}-v^{2}$ then $n=(u-v)(u+v)$ is a factorisation.

The method tests $u$ increasing from $\lceil\sqrt n\rceil$; each test asks whether $u^{2}-n$ is a perfect square. Once $u$ reaches $(a+b)/2$ the value $v=(b-a)/2$ appears, so the trial count is at most $(a+b)/2-\lceil\sqrt n\rceil+1$, which is small exactly when $a\approx b$.

## Worked example

Factor $n=8051$.

**Step 1.** $\sqrt{8051}\approx89.7$, so begin at $u=90$: $u^{2}-n=8100-8051=49=7^{2}$.

**Step 2.** Then $v=7$, and $n=(u-v)(u+v)=83\cdot97$.

**Answer.** $8051=83\cdot97$.

**Check.** $83\cdot97=83\cdot100-83\cdot3=8300-249=8051$, and the trial count was one, consistent with the theorem because the factors are close.

### Common mistake

Applying the method to a semiprime with far-apart factors such as $n=101\cdot7919$ and concluding the method is broken. The trial count here is $(101+7919)/2-\sqrt n\approx4000$, so the cost is governed by factor closeness, not by the size of $n$. The second error is forgetting that $n$ must be odd; an even $n$ needs a power of two stripped first.
