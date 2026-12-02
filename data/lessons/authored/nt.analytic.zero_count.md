# Counting zeta zeros

The number of nontrivial zeros up to a height grows like the height times its logarithm. This density is what makes the zeros a statistical object.

## The counting function

The Riemann-von Mangoldt formula counts zeros with imaginary part between zero and T. Its leading term is T over two pi times the logarithm of T over two pi.

## A tractable height

At a height that is a multiple of two pi the leading count simplifies. The linear factor becomes the multiplier itself.

## Trivial zeros

Trivial zeros sit at negative even integers. Their count up to a magnitude is half that magnitude, so they are far sparser than the nontrivial ones.

To check your understanding, state the leading term, choose a multiple of two pi and locate the sequence.

Zero counting turns an analytic question into an arithmetic one, and the leading constant is the density of zeros per unit of height.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (counting the zeros in the critical strip)

Let $N(T)$ be the number of zeros $\rho=\beta+i\gamma$ with $0<\beta<1$ and $0<\gamma\le T$. Then
$$N(T)=\frac{T}{2\pi}\log\frac{T}{2\pi e}+O(\log T).$$

## Proof

Apply the argument principle to $\xi(s)$, which is entire of order one, on the rectangle with vertices $-1\pm iT$, $2\pm iT$. The change of argument along the vertical line $\Re s=2$ is computed from the Stirling asymptotics of $\Gamma(\tfrac{s}{2})$ and the convergence of $\zeta$ there, the left edge is related to the right by the functional equation, and the horizontal edges contribute $O(\log T)$. Summing gives the stated main term; the first zeros are $\tfrac12\pm14.1347i$, $\tfrac12\pm21.0220i$, $\tfrac12\pm25.0109i$.

### Common mistake

Counting the trivial zeros at the negative even integers: $N(T)$ counts only zeros with $0<\beta<1$ and $0<\gamma\le T$.

## Worked example

**Step 1.** For $T=30$ the zeros with $0<\gamma\le 30$ are $14.1347$, $21.0220$, $25.0109$, so $N(30)=3$.

**Step 2.** The main term is $\dfrac{T}{2\pi}\log\dfrac{T}{2\pi e}=\dfrac{30}{6.2832}\cdot\log\dfrac{30}{17.0793}=4.7746\cdot0.5633=2.6903$.

**Step 3.** The error is bounded by a multiple of $\log T=\log 30=3.4012$, and $2.6903+O(\log T)$ contains the exact count 3.

**Answer.** $N(30)=3$ matches the formula's main term $2.69$ to within the stated error.

**Check.** At $T=50$ the zeros add $30.4249$, $32.9351$, $37.5862$, $40.9187$, $43.3271$, $48.0052$, $49.7738$, so $N(50)=10$; the main term is $7.9577\cdot\log(50/17.0793)=7.9577\cdot1.0740=8.546$, and the $O(\log T)$ correction of about $1.5$ closes the gap.
