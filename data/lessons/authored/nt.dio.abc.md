# The abc conjecture

The abc conjecture bounds a sum by the product of the distinct primes dividing its parts. It is a deep statement about how multiplication and addition interact.

## The radical

The radical of an integer is the product of its distinct prime factors. It forgets multiplicity, so it is usually much smaller than the integer.

## The quality

The quality of a triple a plus b equals c compares the logarithm of c with the logarithm of the radical of the product. Values above one are exceptional.

## Consequences

The conjecture would imply finiteness results for many Diophantine equations. It would also give a new proof of Fermat's last theorem for large exponents.

To check your understanding, factor each part, take logarithms and state a consequence.

The abc conjecture says that a sum of coprime numbers rarely has more multiplicative structure than its parts, and the radical measures that structure.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the abc conjecture, and what is known)

For coprime positive integers with $a+b=c$, define $\operatorname{rad}(abc)$ as the product of the distinct primes dividing $abc$. The abc conjecture asserts that for every $\varepsilon>0$ there is a constant $K_\varepsilon$ with $c\le K_\varepsilon\operatorname{rad}(abc)^{1+\varepsilon}$.

## Proof

This is a conjecture, not a theorem, so no proof is available; what can be proved is the trivial bound $c\le abc$ and the sharper statement that $c/\operatorname{rad}(abc)$ is unbounded, which shows why the $\varepsilon$ is needed. The proof of unboundedness uses the identity $1+(2^{6n}-1)=2^{6n}$ together with the fact that $2^{6n}-1$ has a large square factor.

## Worked example

Take $a=1$, $b=8$, $c=9$: $\operatorname{rad}(72)=2\cdot3=6$, and the "quality" $\log 9/\log 6\approx 1.226>1$. Take $a=1$, $b=48$, $c=49$: $\operatorname{rad}(2352)=\operatorname{rad}(2^4\cdot3\cdot7^2)=2\cdot3\cdot7=42$, quality $\log49/\log42\approx1.041$. Take the famous $a=2$, $b=3^{10}\cdot109=6436343$, $c=235=5\cdot47$: here $\operatorname{rad}(abc)=2\cdot3\cdot109\cdot5\cdot47=153570$ and $c=6436343$ greatly exceeds the radical, which is the celebrated near-counterexample of Eric Reyssat.

**Check.** For $1+8=9$: $1+8=9$ and $6<9$, so the triple has quality above 1, and that is allowed because the conjecture only bounds quality by $1+\varepsilon$ up to a constant.

### Common mistake

Reading the conjecture as $c\le\operatorname{rad}(abc)$. That statement is false — the Reyssat triple refutes it — and the true form has the $1+\varepsilon$ exponent and a constant that may depend on $\varepsilon$.
