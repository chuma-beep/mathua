# Fermat's last theorem

Fermat's last theorem says that no positive cube or higher power is a sum of two like powers. The exponent two is the sole exception.

## The statement

For every integer n greater than two, the equation x to the n plus y to the n equals z to the n has no solution in positive integers.

## The exponent two

Pythagorean triples solve the equation when n equals two. Every primitive triple comes from a pair of coprime integers of opposite parity.

## The proof

Wiles proved the theorem through the modularity of elliptic curves. The proof is hundreds of pages and uses almost none of elementary number theory.

To check your understanding, fix an exponent above two, generate a triple and name modularity.

Fermat's last theorem is the statement that the Pythagorean equation is special to exponent two, and the proof shows why that exponent is alone.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Fermat's last theorem for exponent four)

There are no positive integers $x,y,z$ with $x^4+y^4=z^4$.

## Proof

It suffices to rule out $x^4+y^4=w^2$, since $z^4=(z^2)^2$. Suppose a solution exists and choose one with $w$ minimal; then $x^2,y^2,w$ is a primitive Pythagorean triple, so there are coprime $m>n$, of opposite parity, with $x^2=m^2-n^2$, $y^2=2mn$, $w=m^2+n^2$. Since $x^2+n^2=m^2$ and $m$ is odd, $n$ is even, say $n=2rs$ with coprime $r>s$, giving $m=r^2+s^2$ and $n=2rs$; the equation $y^2=2mn=4rs(r^2+s^2)$ forces $r,s,r^2+s^2$ all to be squares, say $r=a^2$, $s=b^2$, $r^2+s^2=c^2$. Then $a^4+b^4=c^2$, a solution with third coordinate $c<m^2+n^2=w$, contradicting minimality. Hence no solution exists.

## Worked example

Try the smallest possible exponents by hand: $1^4+2^4=17$, not a fourth power; $2^4+3^4=97$, not a fourth power; $3^4+4^4=337$, not a fourth power. The descent says this failure is not an accident of small numbers: any solution of $x^4+y^4=z^2$ would produce a strictly smaller one.

**Check.** The descent halves the size at each step, so it cannot run forever in the positive integers, which is exactly the contradiction needed. Fermat's own marginal note concerned all exponents $n\ge3$; the case $n=4$ is the one elementary descent settles, and Wiles's theorem supplies the rest.

### Common mistake

Assuming the $n=4$ proof generalises to every $n$. It does not: odd prime exponents have no factorisation into a difference of squares of the same shape, which is why $n=3$ needed Euler's arithmetic in $\mathbb Z[\sqrt{-3}]$ and the general case needed modular forms.
